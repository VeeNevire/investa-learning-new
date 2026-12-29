package main

import (
	"context"
	"crypto/md5"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
)

// Hanya container uji lokal. Port 3306 berisi data asli dan tidak pernah dipakai di sini.
const (
	container = "investalearning-dev-db"
	dbHost    = "127.0.0.1"
	dbPort    = "3307"
	dbUser    = "investa"
	dbPass    = "investa_local"
	base      = "parity_base" // salinan dump yang tidak pernah diubah, sumber isi old_ dan new_
)

func openDB(name string) *sql.DB {
	c := mysql.NewConfig()
	c.User, c.Passwd, c.DBName = dbUser, dbPass, name
	c.Net, c.Addr = "tcp", dbHost+":"+dbPort
	c.InterpolateParams = true
	c.Params = map[string]string{
		"sql_mode":          "'NO_AUTO_VALUE_ON_ZERO'", // baris dengan id 0 disalin apa adanya
		"sql_log_bin":       "0",
		"lock_wait_timeout": "20",
	}
	connector, err := mysql.NewConnector(c)
	if err != nil {
		panic(err) // konfigurasinya konstan
	}
	return sql.OpenDB(connector)
}

// prepare memastikan parity_base, old_<modul>, dan new_<modul> terisi. Kunci modul dipegang
// oleh lock sampai koneksinya ditutup, jadi dua orang tidak memakai pasangan yang sama bersamaan.
func prepare(ctx context.Context, lock *sql.Conn, module string, reset bool) error {
	if err := getLock(ctx, lock, base); err != nil {
		return err
	}
	if !ready(ctx, lock, base) {
		fmt.Println("mengisi", base, "dari dump, sekitar setengah menit")
		if err := loadBase(ctx, lock); err != nil {
			return err
		}
	}
	if _, err := lock.ExecContext(ctx, "DO RELEASE_LOCK(?)", base); err != nil {
		return err
	}
	if err := getLock(ctx, lock, "parity_"+module); err != nil {
		return err
	}
	for _, name := range []string{"old_" + module, "new_" + module} {
		if reset || !ready(ctx, lock, name) {
			fmt.Println("mengisi", name)
			if err := copyBase(ctx, lock, name); err != nil {
				return fmt.Errorf("mengisi %s: %w", name, err)
			}
		}
	}
	return nil
}

func getLock(ctx context.Context, c *sql.Conn, name string) error {
	var got sql.NullInt64
	if err := c.QueryRowContext(ctx, "SELECT GET_LOCK(?, 0)", name).Scan(&got); err != nil {
		return fmt.Errorf("database uji tidak bisa dipakai, apakah container %s jalan? %w", container, err)
	}
	if got.Int64 == 1 {
		return nil
	}
	fmt.Println("menunggu", name, "yang sedang dipakai proses parity lain")
	if err := c.QueryRowContext(ctx, "SELECT GET_LOCK(?, 900)", name).Scan(&got); err != nil {
		return err
	}
	if got.Int64 != 1 {
		return fmt.Errorf("%s masih dipakai proses parity lain", name)
	}
	return nil
}

// ready bernilai benar jika database terisi sampai selesai: catatannya baru ditulis di akhir pengisian.
func ready(ctx context.Context, c *sql.Conn, name string) bool {
	var n int
	c.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+base+"._state WHERE db = ?", name).Scan(&n)
	return n > 0
}

func loadBase(ctx context.Context, c *sql.Conn) error {
	dir := os.Getenv("PARITY_DUMP_DIR")
	if dir == "" {
		return errors.New("isi PARITY_DUMP_DIR dengan folder yang berisi inti.sql dan kecil.sql")
	}
	if err := execAll(ctx, c, "DROP DATABASE IF EXISTS "+base, "CREATE DATABASE "+base); err != nil {
		return err
	}
	for _, name := range []string{"inti.sql", "kecil.sql"} {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, "docker", "exec", "-i", container,
			"mysql", "-u"+dbUser, "-p"+dbPass, "--init-command=SET sql_log_bin=0", base)
		cmd.Stdin = f
		out, err := cmd.CombinedOutput()
		f.Close()
		if err != nil {
			return fmt.Errorf("memuat %s: %w\n%s", name, err, out)
		}
	}
	return execAll(ctx, c,
		"CREATE TABLE "+base+"._state (db VARCHAR(64), tbl VARCHAR(64), n BIGINT, PRIMARY KEY (db, tbl))",
		"INSERT INTO "+base+"._state VALUES ('"+base+"', '', 0)")
}

func copyBase(ctx context.Context, c *sql.Conn, name string) error {
	tables, err := column(ctx, c, `SELECT TABLE_NAME FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME <> '_state' ORDER BY DATA_LENGTH DESC`, base)
	if err != nil {
		return err
	}
	err = execAll(ctx, c,
		"DELETE FROM "+base+"._state WHERE db = '"+name+"'",
		"DROP DATABASE IF EXISTS `"+name+"`",
		"CREATE DATABASE `"+name+"`")
	if err != nil {
		return err
	}
	s := side{name: name, db: openDB(name)}
	defer s.db.Close()

	// Sebagian besar waktunya habis menunggu disk, jadi beberapa tabel sekaligus jauh lebih cepat.
	queue, errs := make(chan string), make(chan error, 4)
	for range cap(errs) {
		go func() {
			var err error
			for t := range queue {
				if err == nil {
					err = execAll(ctx, s.db, fmt.Sprintf("CREATE TABLE `%s` LIKE %s.`%s`", t, base, t), refill(t))
				}
			}
			errs <- err
		}()
	}
	for _, t := range tables {
		queue <- t
	}
	close(queue)
	for range cap(errs) {
		err = errors.Join(err, <-errs)
	}
	if err != nil {
		return err
	}
	// Tanpa ANALYZE, urutan baris query tanpa ORDER BY bisa berbeda antara old_ dan new_.
	if err := execAll(ctx, s.db, "ANALYZE TABLE `"+strings.Join(tables, "`, `")+"`"); err != nil {
		return err
	}
	return s.markClean(ctx, tables)
}

func refill(table string) string {
	return fmt.Sprintf("INSERT INTO `%s` SELECT * FROM %s.`%s`", table, base, table)
}

type conn interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// column menjalankan query satu kolom.
func column(ctx context.Context, c conn, query string, args ...any) (out []string, err error) {
	rows, err := c.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func execAll(ctx context.Context, c conn, stmts ...string) error {
	for _, q := range stmts {
		if _, err := c.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	return nil
}

// side adalah satu database uji: old_<modul> atau new_<modul>.
type side struct {
	name  string
	db    *sql.DB
	clean map[string]int64 // jumlah penulisan tiap tabel saat isinya terakhir kali sama dengan parity_base
}

// counts membaca jumlah baris yang pernah ditulis per tabel. MySQL menghitungnya sendiri,
// sehingga penulisan ke tabel yang tidak disebut di file kasus tetap ketahuan.
func (s *side) counts(ctx context.Context) (map[string]int64, error) {
	return s.readCounts(ctx, `SELECT OBJECT_NAME, COUNT_WRITE FROM performance_schema.table_io_waits_summary_by_table
		WHERE OBJECT_TYPE = 'TABLE' AND OBJECT_SCHEMA = ?`)
}

func (s *side) readCounts(ctx context.Context, query string) (map[string]int64, error) {
	rows, err := s.db.QueryContext(ctx, query, s.name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var t string
		var n int64
		if err := rows.Scan(&t, &n); err != nil {
			return nil, err
		}
		out[t] = n
	}
	return out, rows.Err()
}

// written mengembalikan tabel yang ditulis sejak hitungan since.
func (s *side) written(ctx context.Context, since map[string]int64) ([]string, error) {
	now, err := s.counts(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, t := range sortedKeys(now) {
		if now[t] != since[t] {
			out = append(out, t)
		}
	}
	return out, nil
}

// restore mengembalikan isi tabel ke parity_base, termasuk nomor auto-increment berikutnya.
// Hanya baris yang berubah yang ditulis ulang; tabel tanpa primary key diisi ulang seluruhnya.
func (s *side) restore(ctx context.Context, tables []string, known map[string]map[string]any) error {
	if len(tables) == 0 {
		return nil
	}
	for _, t := range tables {
		pk, err := column(ctx, s.db, `SELECT COLUMN_NAME FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND CONSTRAINT_NAME = 'PRIMARY' ORDER BY ORDINAL_POSITION`, base, t)
		if err != nil {
			return err
		}
		if len(pk) == 0 {
			if err := execAll(ctx, s.db, "TRUNCATE TABLE `"+t+"`", refill(t)); err != nil {
				return err
			}
			continue
		}
		changed := known[t]
		if changed == nil {
			if changed, err = s.changes(ctx, t); err != nil {
				return err
			}
		}
		if err := s.eachKey(ctx, "DELETE FROM `"+t+"`", pk, changed["+"].([]any)); err != nil {
			return err
		}
		if err := s.eachKey(ctx, refill(t), pk, changed["-"].([]any)); err != nil {
			return err
		}
		if err := execAll(ctx, s.db, "ALTER TABLE `"+t+"` AUTO_INCREMENT = 1"); err != nil { // menjadi id terbesar + 1
			return err
		}
	}
	return s.markClean(ctx, tables)
}

// eachKey menjalankan query untuk baris-baris dengan primary key yang sama dengan rows, 500 baris sekali jalan.
func (s *side) eachKey(ctx context.Context, query string, pk []string, rows []any) error {
	for len(rows) > 0 {
		n := min(len(rows), 500)
		var args []any
		for _, r := range rows[:n] {
			for _, col := range pk {
				args = append(args, r.(map[string]any)[col])
			}
		}
		mark := "(" + strings.Repeat("?,", len(pk)-1) + "?)"
		where := " WHERE (`" + strings.Join(pk, "`,`") + "`) IN (" + strings.Repeat(mark+",", n-1) + mark + ")"
		if _, err := s.db.ExecContext(ctx, query+where, args...); err != nil {
			return fmt.Errorf("%s: %w", query, err)
		}
		rows = rows[n:]
	}
	return nil
}

// markClean mencatat hitungan penulisan saat ini sebagai keadaan bersih, supaya perubahan
// di luar runner ketahuan pada pemakaian berikutnya.
func (s *side) markClean(ctx context.Context, tables []string) error {
	now, err := s.counts(ctx)
	if err != nil {
		return err
	}
	s.clean = now
	var values []string
	for _, t := range tables {
		values = append(values, fmt.Sprintf("('%s', '%s', %d)", s.name, t, now[t]))
	}
	return execAll(ctx, s.db, "REPLACE INTO "+base+"._state VALUES "+strings.Join(values, ", "))
}

// heal memulihkan tabel yang berubah di luar runner, atau karena runner sebelumnya terputus.
func (s *side) heal(ctx context.Context) error {
	var err error
	if s.clean, err = s.readCounts(ctx, "SELECT tbl, n FROM "+base+"._state WHERE db = ?"); err != nil {
		return err
	}
	tables, err := s.written(ctx, s.clean)
	if err != nil {
		return err
	}
	return s.restore(ctx, tables, nil)
}

type signature = [md5.Size]byte

// baseRows menghitung sidik jari tiap baris tabel di parity_base. Isinya tetap, jadi cukup dibaca sekali.
var baseRows = map[string]map[signature]int{}

// changes mengembalikan baris yang berbeda dari parity_base: "+" isi sesudah, "-" isi sebelum.
// UPDATE menghasilkan satu baris di keduanya.
func (s *side) changes(ctx context.Context, table string) (map[string]any, error) {
	if baseRows[table] == nil {
		seen := map[signature]int{}
		err := s.scan(ctx, base, table, func(sig signature, _ func() any) { seen[sig]++ })
		if err != nil {
			return nil, err
		}
		baseRows[table] = seen
	}
	added, removed, left, missing := []any{}, []any{}, maps.Clone(baseRows[table]), 0
	for _, n := range left {
		missing += n
	}
	err := s.scan(ctx, s.name, table, func(sig signature, row func() any) {
		if left[sig] > 0 {
			left[sig]--
			missing--
		} else {
			added = append(added, row())
		}
	})
	if err != nil || missing == 0 {
		return map[string]any{"+": added, "-": removed}, err
	}
	err = s.scan(ctx, base, table, func(sig signature, row func() any) {
		if left[sig] > 0 {
			left[sig]--
			removed = append(removed, row())
		}
	})
	return map[string]any{"+": added, "-": removed}, err
}

func (s *side) scan(ctx context.Context, db, table string, visit func(signature, func() any)) error {
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf("SELECT * FROM `%s`.`%s`", db, table))
	if err != nil {
		return err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return err
	}
	raw, dest := make([]sql.RawBytes, len(cols)), make([]any, len(cols))
	for i := range raw {
		dest[i] = &raw[i]
	}
	var buf []byte
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		buf = buf[:0]
		for _, v := range raw {
			buf = fmt.Appendf(buf, "%t%d:", v == nil, len(v))
			buf = append(buf, v...)
		}
		visit(md5.Sum(buf), func() any {
			row := map[string]any{}
			for i, c := range cols {
				row[c] = cell(raw[i])
			}
			return row
		})
	}
	return rows.Err()
}

func cell(v []byte) any {
	if v == nil {
		return nil
	}
	if !utf8.Valid(v) {
		return fmt.Sprintf("%x", v)
	}
	return string(v)
}

// lookup menjalankan query vars. Kunci "u,p" mengisi dua variabel dari dua kolom pada baris yang sama.
func (s *side) lookup(ctx context.Context, names, query string, into map[string]string) error {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("vars %s: %w", names, err)
	}
	defer rows.Close()
	keys := strings.Split(names, ",")
	values, dest := make([]sql.NullString, len(keys)), make([]any, len(keys))
	for i := range values {
		dest[i] = &values[i]
	}
	if !rows.Next() {
		return fmt.Errorf("vars %s: query tidak menghasilkan baris", names)
	}
	if err := rows.Scan(dest...); err != nil {
		return fmt.Errorf("vars %s: %w", names, err)
	}
	for i, k := range keys {
		into[strings.TrimSpace(k)] = values[i].String
	}
	return nil
}
