package golden

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
)

// passwordHashMask stands for users.password_hash in LogicalSum: argon2id salts are random, so the hashes are not
// reproducible; the recorder verifies each one against the fixture password instead.
const passwordHashMask = "<argon2id>"

// LogicalSum is the SHA-256 of a canonical dump of a SQLite file: sqlite_master's rows, then every table's rows in
// rowid order, each value typed. users.password_hash is masked (passwordHashMask) once it is checked to be argon2id.
func LogicalSum(path string) (string, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		return "", err
	}
	defer db.Close()
	var b strings.Builder
	var names []string
	rows, err := db.Query(`SELECT type, name, tbl_name, COALESCE(sql, '') FROM sqlite_master ORDER BY type, name`)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var typ, name, tbl, ddl string
		if err := rows.Scan(&typ, &name, &tbl, &ddl); err != nil {
			rows.Close()
			return "", err
		}
		fmt.Fprintf(&b, "master %q %q %q %q\n", typ, name, tbl, ddl)
		if typ == "table" && !strings.HasPrefix(name, "sqlite_") {
			names = append(names, name)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	for _, t := range names {
		fmt.Fprintf(&b, "table %q\n", t)
		rows, err := db.Query(`SELECT * FROM "` + t + `" ORDER BY rowid`)
		if err != nil {
			return "", err
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				rows.Close()
				return "", err
			}
			for i, c := range cols {
				v := vals[i]
				if t == "users" && c == "password_hash" {
					s, ok := v.(string)
					if !ok || !strings.HasPrefix(s, "$argon2id$") {
						rows.Close()
						return "", fmt.Errorf("%s: users.password_hash is not argon2id", path)
					}
					v = passwordHashMask
				}
				fmt.Fprintf(&b, "%s=%s ", c, typed(v))
			}
			b.WriteString("\n")
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return "", err
		}
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:]), nil
}

func typed(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case int64:
		return fmt.Sprintf("int:%d", x)
	case float64:
		return fmt.Sprintf("real:%v", x)
	case string:
		return fmt.Sprintf("text:%q", x)
	case []byte:
		return "blob:" + hex.EncodeToString(x)
	}
	return fmt.Sprintf("other:%T:%v", v, v)
}
