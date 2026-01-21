package main

import (
	"os"

	"github.com/go-mysql-org/go-mysql/replication"
)

func main() {
	p := replication.NewBinlogParser()

	f := func(e *replication.BinlogEvent) error {
		e.Dump(os.Stdout)
		return nil
	}

	err := p.ParseFile("/var/lib/mysql/slave/relay-bin.000004", 0, f)
	if err != nil {
		println(err.Error())
	}
}
