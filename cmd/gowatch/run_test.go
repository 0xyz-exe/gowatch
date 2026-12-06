package main

import (
	"context"
	"database/sql"
	"net"
	"net/netip"
	"strconv"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRunPersistsTCPSuccessAndFailure(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE monitors(id INTEGER PRIMARY KEY,name TEXT,target TEXT,type TEXT,interval_seconds INTEGER,timeout_seconds INTEGER,enabled INTEGER,status TEXT,created_at TEXT); CREATE TABLE checks(id INTEGER PRIMARY KEY,monitor_id INTEGER,checked_at TEXT,ok INTEGER,latency_ms INTEGER,status_code INTEGER,error TEXT);`)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO monitors(id,name,target,type,interval_seconds,timeout_seconds,enabled,status,created_at) VALUES(1,'live',?, 'tcp',60,2,1,'PENDING','now'),(2,'disabled',?,'tcp',60,2,0,'PAUSED','now'),(3,'missing','127.0.0.1:1','tcp',60,2,1,'PENDING','now')`, net.JoinHostPort("127.0.0.1", port), "127.0.0.1:1"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &App{db: db, ctx: ctx, resolver: func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}}
	a.run(2)
	a.run(1)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	a.run(3)
	rows, err := db.Query(`SELECT monitor_id,ok,error FROM checks ORDER BY monitor_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[int64]struct {
		ok      int
		message string
	}{}
	for rows.Next() {
		var id int64
		var result struct {
			ok      int
			message string
		}
		if err := rows.Scan(&id, &result.ok, &result.message); err != nil {
			t.Fatal(err)
		}
		got[id] = result
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if got[1].ok != 1 || got[1].message != "" {
		t.Errorf("success row=%+v", got[1])
	}
	if got[3].ok != 0 || got[3].message != "destination unavailable" {
		t.Errorf("failure row=%+v", got[3])
	}
	var disabled int
	if err := db.QueryRow("SELECT COUNT(*) FROM checks WHERE monitor_id=2").Scan(&disabled); err != nil || disabled != 0 {
		t.Errorf("disabled monitor checks=%s; err=%v", strconv.Itoa(disabled), err)
	}
}
