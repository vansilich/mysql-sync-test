// go-mysqlbinlog: a simple binlog tool to sync remote MySQL binlog.
// go-mysqlbinlog supports semi-sync mode like facebook mysqlbinlog.
// see http://yoshinorimatsunobu.blogspot.com/2014/04/semi-synchronous-replication-at-facebook.html
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/pingcap/errors"

	"github.com/go-mysql-org/go-mysql/mysql"
	"github.com/go-mysql-org/go-mysql/replication"
)

func main() {
	flag.Parse()

	cfg := replication.BinlogSyncerConfig{
		ServerID: 101,
		Flavor:   "mysql",

		Host:                 "mysql-slave",
		Port:                 uint16(3306),
		User:                 "replicator",
		Password:             "replicator_password",
		RawModeEnabled:       false,
		SemiSyncEnabled:      false,
		UseDecimal:           true,
		MaxReconnectAttempts: 10,
	}

	logOpts := &slog.HandlerOptions{
		AddSource: true,
	}

	cfg.Logger = slog.New(slog.NewTextHandler(os.Stdout, logOpts))

	err := mysql.ValidateFlavor("mysql")
	if err != nil {
		fmt.Printf("Flavor error: %v\n", errors.ErrorStack(err))
		return
	}

	b := replication.NewBinlogSyncer(cfg)

	gtid := "7bec5198-f6f0-11f0-aead-86b13c00e1bd:1-19,7c11a33b-f6f0-11f0-a125-7eee550844af:1-5" // TODO 7bec5198-f6f0-11f0-aead-86b13c00e1bd:11

	var s *replication.BinlogStreamer
	gset, err := mysql.ParseGTIDSet("mysql", gtid) // TODO вставть gtid
	if err != nil {
		fmt.Printf("Failed to parse gtid %s with flavor %s, error: %v\n", gtid, "mysql", errors.ErrorStack(err))
	}
	s, err = b.StartSyncGTID(gset)
	if err != nil {
		fmt.Printf("Start sync by GTID error: %v\n", errors.ErrorStack(err))
		return
	}

	for {
		e, err := s.GetEvent(context.Background())
		if err != nil {
			// Try to output all left events
			events := s.DumpEvents()
			for _, e := range events {
				e.Dump(os.Stdout)
			}
			fmt.Printf("Get event error: %v\n", errors.ErrorStack(err))
			return
		}

		e.Dump(os.Stdout)
	}
}
