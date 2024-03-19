// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/pprof/profile"
)

type Transformation struct {
	From string
	To   string
}

func (t *Transformation) String() string {
	return t.From+"="+t.To
}

func (t *Transformation) Set(v string) error {
	// TODO(prattmic): offer some escaping mechanism
	from, to, ok := strings.Cut(v, "=")
	if !ok {
		return fmt.Errorf("transformation must be in the form from=to")
	}
	t.From = from
	t.To = to
	return nil
}

var (
	mappingFile Transformation
)

func init() {
	flag.Var(&mappingFile, "mapping-file", "rename mapping filename. format: from=to")
}

func run() error {
	p, err := profile.Parse(os.Stdin)
	if err != nil {
		return fmt.Errorf("error reading profile: %w", err)
	}

	for _, m := range p.Mapping {
		if mappingFile.From != "" && m.File == mappingFile.From {
			m.File = mappingFile.To
		}
	}

	if err := p.Write(os.Stdout); err != nil {
		return fmt.Errorf("error writing profile: %w", err)
	}

	return nil
}

func main() {
	flag.Parse()

	if err := run(); err != nil {
		log.Fatal(err)
	}
}
