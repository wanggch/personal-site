// 技术预研原型（一次性代码，不搬进正式代码）。
// 验证 S-01 全文搜索、S-03 批量 upsert 耗时、S-04 在线备份，并报告内存（S-05）。
// 用法：sqlitecheck -dir <临时目录>
package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

var failed int

func check(name string, ok bool, detail string) {
	mark := "通过"
	if !ok {
		mark = "失败"
		failed++
	}
	fmt.Printf("  [%s] %s %s\n", mark, name, detail)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func open(path string) *sql.DB {
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)" +
		"&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)"
	db, err := sql.Open("sqlite", dsn)
	must(err)
	return db
}

const schema = `
CREATE TABLE prompts(
  id INTEGER PRIMARY KEY,
  external_id TEXT UNIQUE,
  title TEXT NOT NULL,
  content TEXT NOT NULL,
  summary TEXT NOT NULL DEFAULT '',
  copywriting TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  content_hash TEXT NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX idx_prompts_hash ON prompts(content_hash);
-- 外部内容表：只索引 title/content/summary，不索引 copywriting
CREATE VIRTUAL TABLE prompts_fts USING fts5(
  title, content, summary, content='prompts', content_rowid='id', tokenize='trigram');
CREATE TRIGGER prompts_ai AFTER INSERT ON prompts BEGIN
  INSERT INTO prompts_fts(rowid,title,content,summary) VALUES(new.id,new.title,new.content,new.summary);
END;
CREATE TRIGGER prompts_ad AFTER DELETE ON prompts BEGIN
  INSERT INTO prompts_fts(prompts_fts,rowid,title,content,summary) VALUES('delete',old.id,old.title,old.content,old.summary);
END;
CREATE TRIGGER prompts_au AFTER UPDATE ON prompts BEGIN
  INSERT INTO prompts_fts(prompts_fts,rowid,title,content,summary) VALUES('delete',old.id,old.title,old.content,old.summary);
  INSERT INTO prompts_fts(rowid,title,content,summary) VALUES(new.id,new.title,new.content,new.summary);
END;
`

func norm(s string) string { return strings.Join(strings.Fields(s), " ") }

func contentHash(title, content string) string {
	h := sha256.Sum256([]byte(norm(title) + "\n" + norm(content)))
	return hex.EncodeToString(h[:])
}

type item struct {
	extID, title, content, summary, copywriting, status string
}

func insert(tx *sql.Tx, it item) {
	_, err := tx.Exec(`INSERT INTO prompts(external_id,title,content,summary,copywriting,status,content_hash,updated_at)
		VALUES(?,?,?,?,?,?,?,?)`, nullable(it.extID), it.title, it.content, it.summary, it.copywriting,
		it.status, contentHash(it.title, it.content), time.Now().UnixMilli())
	must(err)
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// search 实现 PRD R-12：多词 AND；>=3 个字符走 FTS5 MATCH，1~2 个字符退回 LIKE。只搜已发布内容。
func search(db *sql.DB, q string) []int64 {
	var conds []string
	var args []any
	for _, term := range strings.Fields(q) {
		if utf8.RuneCountInString(term) >= 3 {
			conds = append(conds, "p.id IN (SELECT rowid FROM prompts_fts WHERE prompts_fts MATCH ?)")
			args = append(args, `"`+strings.ReplaceAll(term, `"`, `""`)+`"`)
		} else {
			esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(term)
			like := "%" + esc + "%"
			conds = append(conds, `(p.title LIKE ? ESCAPE '\' OR p.content LIKE ? ESCAPE '\' OR p.summary LIKE ? ESCAPE '\')`)
			args = append(args, like, like, like)
		}
	}
	if len(conds) == 0 {
		return nil
	}
	rows, err := db.Query("SELECT p.id FROM prompts p WHERE p.status='published' AND "+
		strings.Join(conds, " AND ")+" ORDER BY p.id", args...)
	must(err)
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		must(rows.Scan(&id))
		ids = append(ids, id)
	}
	return ids
}

func same(a, b []int64) bool { return fmt.Sprint(a) == fmt.Sprint(b) }

// ---------- S-01 ----------
func s01(dir string) *sql.DB {
	fmt.Println("== S-01 FTS5 + trigram 中文搜索")
	db := open(filepath.Join(dir, "content.db"))
	db.SetMaxOpenConns(4)

	var ver string
	must(db.QueryRow("select sqlite_version()").Scan(&ver))
	var fts5 int
	rows, err := db.Query("PRAGMA compile_options")
	must(err)
	for rows.Next() {
		var opt string
		must(rows.Scan(&opt))
		if opt == "ENABLE_FTS5" {
			fts5 = 1
		}
	}
	rows.Close()
	check("SQLite 版本 >= 3.34（trigram 需要）", ver >= "3.34", "实际 "+ver)
	check("编译选项含 ENABLE_FTS5", fts5 == 1, "")

	_, err = db.Exec(schema)
	check("创建 trigram 全文索引表", err == nil, fmt.Sprint(err))
	must(err)

	tx, _ := db.Begin()
	data := []item{
		{"e1", "雨夜窗边胶片感人像", "一位年轻女性站在挂满雨滴的复古木窗旁，35mm 胶片感，柔和逆光，人像特写。", "雨夜冷暖光对比", "窗外是冷雨，窗内是暖光。", "published"}, // id 1
		{"e2", "国风山水插画", "青绿山水，远山云雾，留白构图，国风插画。", "", "", "published"},                                         // id 2
		{"e3", "赛博朋克街头人像", "霓虹灯下的雨后街头，人像半身，赛博朋克风格。", "", "", "published"},                                     // id 3
		{"e4", "胶片感静物", "桌上的老相机与咖啡杯，胶片感，暖色调。", "", "", "draft"},                                               // id 4 草稿
		{"e5", "产品渲染白底", "白底产品渲染，柔光箱布光，干净阴影。", "", "", "published"},                                           // id 5
	}
	for _, it := range data {
		insert(tx, it)
	}
	must(tx.Commit())

	cases := []struct {
		q    string
		want []int64
		note string
	}{
		{"人像", []int64{1, 3}, "2 字，走 LIKE"},
		{"胶片感", []int64{1}, "3 字，走 MATCH；草稿 4 不应出现"},
		{"雨夜 人像", []int64{1}, "两个 2 字词 AND"},
		{"窗边 胶片感", []int64{1}, "2 字 + 3 字混合"},
		{"35mm", []int64{1}, "英文数字"},
		{"山", []int64{2}, "1 字"},
		{"不存在的词", nil, "无结果"},
		{"冷雨", nil, "只出现在文案里，不应被搜到（R-01）"},
		{"人像一位", nil, "标题结尾 + 正文开头，跨字段不应拼接命中"},
	}
	for _, c := range cases {
		got := search(db, c.q)
		check(fmt.Sprintf("搜索「%s」", c.q), same(got, c.want), fmt.Sprintf("（%s）期望 %v 实际 %v", c.note, c.want, got))
	}

	// 对照：证明「2 字词必须退回 LIKE」这个判断成立——直接 MATCH 2 字词应搜不到
	var n int
	must(db.QueryRow(`SELECT count(*) FROM prompts_fts WHERE prompts_fts MATCH '"人像"'`).Scan(&n))
	check("对照：2 字词直接 MATCH 搜不到（说明需要 LIKE 回退）", n == 0, fmt.Sprintf("MATCH 命中 %d 条", n))
	// 对照：文案确实写进了主表，只是没被索引（证明上面「冷雨」搜不到不是因为数据没写入）
	must(db.QueryRow(`SELECT count(*) FROM prompts WHERE copywriting LIKE '%冷雨%'`).Scan(&n))
	check("对照：文案在主表中存在", n == 1, fmt.Sprintf("命中 %d 条", n))

	// 规模：灌 1 万条后各查一次
	words := []string{"人像", "胶片感", "国风", "山水", "赛博朋克", "霓虹", "雨夜", "逆光", "浅景深", "电影感", "海报", "产品渲染", "插画", "水彩", "古风", "街头", "特写", "柔光", "冷暖对比", "复古"}
	r := rand.New(rand.NewSource(1))
	t0 := time.Now()
	tx, _ = db.Begin()
	for i := 0; i < 10000; i++ {
		var b strings.Builder
		for j := 0; j < 40; j++ {
			b.WriteString(words[r.Intn(len(words))])
			b.WriteString("，")
		}
		insert(tx, item{"", fmt.Sprintf("批量提示词 %d", i), b.String(), "", "内部文案", "published"})
	}
	must(tx.Commit())
	fmt.Printf("  写入 1 万条（每条约 %d 字）耗时 %v\n", 40*3, time.Since(t0).Round(time.Millisecond))
	for _, q := range []string{"人像", "胶片感", "赛博朋克 霓虹", "冷暖对比 特写"} {
		t := time.Now()
		ids := search(db, q)
		fmt.Printf("  1 万条下搜索「%s」：%d 条，%v\n", q, len(ids), time.Since(t).Round(time.Microsecond))
	}
	return db
}

// ---------- S-03 ----------
func s03(db *sql.DB) {
	fmt.Println("== S-03 200 条批量 upsert（含全文索引更新）")
	for round := 1; round <= 3; round++ {
		t := time.Now()
		tx, _ := db.Begin()
		var created, updated int
		for i := 0; i < 200; i++ {
			ext := fmt.Sprintf("batch-%d", i+(round-1)*100) // 第 2、3 轮有一半是已存在的
			title := fmt.Sprintf("批量导入 %s %s", ext, []string{"", "一轮标记", "二轮标记", "三轮标记"}[round])
			content := strings.Repeat("雨夜窗边胶片感人像，35mm，浅景深。", 6)
			var id int64
			err := tx.QueryRow("SELECT id FROM prompts WHERE external_id=?", ext).Scan(&id)
			if err == sql.ErrNoRows {
				insert(tx, item{ext, title, content, "", "文案", "published"})
				created++
			} else {
				must(err)
				_, err = tx.Exec("UPDATE prompts SET title=?, content=?, content_hash=?, updated_at=? WHERE id=?",
					title, content, contentHash(title, content), time.Now().UnixMilli(), id)
				must(err)
				updated++
			}
		}
		must(tx.Commit())
		d := time.Since(t)
		check(fmt.Sprintf("第 %d 轮：新增 %d、更新 %d", round, created, updated), d < 2*time.Second, "耗时 "+d.Round(time.Millisecond).String())
	}
	// 更新后旧内容不应再被搜到、新内容能搜到
	// batch-0..99 只在第 1 轮写过；100..199 第 2 轮更新；200..399 最后在第 3 轮写入。
	// 如果更新时没从全文索引删掉旧内容，「一轮标记」「二轮标记」会多出被覆盖的那些条。
	for _, c := range []struct {
		q    string
		want int
	}{{"一轮标记", 100}, {"二轮标记", 100}, {"三轮标记", 200}} {
		got := search(db, c.q)
		check("更新后全文索引同步：「"+c.q+"」", len(got) == c.want, fmt.Sprintf("命中 %d 条（期望 %d）", len(got), c.want))
	}
}

// ---------- S-04 ----------
func s04(dir string, db *sql.DB) {
	fmt.Println("== S-04 写入进行中执行 VACUUM INTO 在线备份")
	var stop atomic.Bool
	var mu sync.Mutex
	var lat []time.Duration
	var backupStart, backupEnd time.Time
	var maxDuring time.Duration
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // 单个写入协程，模拟持续写入
		defer wg.Done()
		i := 0
		for !stop.Load() {
			t := time.Now()
			_, err := db.Exec(`INSERT INTO prompts(title,content,status,content_hash,updated_at) VALUES(?,?,?,?,?)`,
				fmt.Sprintf("备份期间写入 %d", i), "备份期间写入的内容", "published", fmt.Sprint(i), time.Now().UnixMilli())
			must(err)
			d := time.Since(t)
			mu.Lock()
			lat = append(lat, d)
			if !backupStart.IsZero() && backupEnd.IsZero() && d > maxDuring {
				maxDuring = d
			}
			mu.Unlock()
			i++
			time.Sleep(2 * time.Millisecond)
		}
	}()
	time.Sleep(time.Second)
	var before int
	must(db.QueryRow("SELECT count(*) FROM prompts").Scan(&before))
	backup := filepath.Join(dir, "backup.db")
	mu.Lock()
	backupStart = time.Now()
	mu.Unlock()
	_, err := db.Exec("VACUUM INTO ?", backup)
	mu.Lock()
	backupEnd = time.Now()
	mu.Unlock()
	must(err)
	time.Sleep(time.Second)
	stop.Store(true)
	wg.Wait()
	var after int
	must(db.QueryRow("SELECT count(*) FROM prompts").Scan(&after))

	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	fmt.Printf("  备份耗时 %v；期间共写入 %d 次，单次写入 P50 %v、最大 %v；备份进行中的最大写入耗时 %v\n",
		backupEnd.Sub(backupStart).Round(time.Millisecond), len(lat), lat[len(lat)/2].Round(time.Microsecond),
		lat[len(lat)-1].Round(time.Microsecond), maxDuring.Round(time.Microsecond))
	check("备份期间写入没有被卡住超过 1 秒", maxDuring < time.Second, "")

	bdb, err := sql.Open("sqlite", "file:"+backup+"?mode=ro")
	must(err)
	var ic string
	must(bdb.QueryRow("PRAGMA integrity_check").Scan(&ic))
	var bn int
	must(bdb.QueryRow("SELECT count(*) FROM prompts").Scan(&bn))
	var fn int
	must(bdb.QueryRow(`SELECT count(*) FROM prompts_fts WHERE prompts_fts MATCH '"胶片感"'`).Scan(&fn))
	bdb.Close()
	check("备份 integrity_check", ic == "ok", "结果 "+ic)
	check("备份行数介于备份前后之间", bn >= before && bn <= after, fmt.Sprintf("备份前 %d、备份 %d、结束 %d", before, bn, after))
	check("备份里的全文索引可用", fn > 0, fmt.Sprintf("MATCH 命中 %d 条", fn))

	// 对照：故意损坏一份备份，确认 integrity_check 能发现问题（证明检测方法有效）
	raw, err := os.ReadFile(backup)
	must(err)
	bad := filepath.Join(dir, "backup-corrupted.db")
	r := rand.New(rand.NewSource(2))
	for off := len(raw) / 3; off < len(raw)/3+8*4096 && off < len(raw); off++ {
		raw[off] = byte(r.Intn(256))
	}
	must(os.WriteFile(bad, raw, 0o600))
	cdb, _ := sql.Open("sqlite", "file:"+bad+"?mode=ro")
	var cres string
	err = cdb.QueryRow("PRAGMA integrity_check").Scan(&cres)
	cdb.Close()
	detected := err != nil || cres != "ok"
	detail := cres
	if err != nil {
		detail = err.Error()
	}
	if len(detail) > 80 {
		detail = detail[:80] + "…"
	}
	check("对照：损坏的备份能被 integrity_check 发现", detected, "结果 "+detail)
}

func memReport(label string) {
	runtime.GC()
	debug.FreeOSMemory()
	if b, err := os.ReadFile("/proc/self/status"); err == nil { // Linux
		var rss, hwm string
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "VmRSS:") {
				rss = strings.TrimSpace(strings.TrimPrefix(l, "VmRSS:"))
			}
			if strings.HasPrefix(l, "VmHWM:") {
				hwm = strings.TrimSpace(strings.TrimPrefix(l, "VmHWM:"))
			}
		}
		fmt.Printf("  内存[%s] 当前 RSS %s，峰值 RSS %s\n", label, rss, hwm)
		return
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fmt.Printf("  内存[%s] Go 堆 %.1f MB（非 Linux，无 RSS 数据，峰值见 rusage）\n", label, float64(ms.HeapAlloc)/1e6)
}

func main() {
	dir := flag.String("dir", "", "临时数据目录")
	flag.Parse()
	if *dir == "" {
		d, err := os.MkdirTemp("", "spike-")
		must(err)
		*dir = d
	}
	must(os.MkdirAll(*dir, 0o700))
	fmt.Printf("运行环境：%s/%s，%s，CPU %d\n", runtime.GOOS, runtime.GOARCH, runtime.Version(), runtime.NumCPU())
	memReport("启动")

	// 空闲基线：打开一个小库、建表、查询一次后的常驻内存
	idle := open(filepath.Join(*dir, "idle.db"))
	_, err := idle.Exec(schema)
	must(err)
	search(idle, "人像")
	memReport("打开数据库并查询一次后（空闲基线）")
	idle.Close()

	db := s01(*dir)
	memReport("S-01 后")
	s03(db)
	s04(*dir, db)
	db.Close()
	memReport("全部结束")
	peakRSS()

	if failed > 0 {
		fmt.Printf("结果：%d 项失败\n", failed)
		os.Exit(1)
	}
	fmt.Println("结果：全部通过")
}
