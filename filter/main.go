// Binary filter filters pprof profiles to samples that contain multiple
// specified frames.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/google/pprof/profile"
)

var (
	frameList = flag.String("frames", "", "comma separated function names to filter for. samples must match all frames.")
)

func main() {
	flag.Parse()
	if err := run(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(in io.Reader, out io.Writer) error {
	frames := strings.Split(*frameList, ",")
	if len(frames) == 0 {
		return fmt.Errorf("missing required -frames")
	}

	p, err := profile.Parse(in)
	if err != nil {
		return fmt.Errorf("error parsing profile: %v", err)
	}

	var samples []*profile.Sample
	for _, s := range p.Sample {
		if matchSample(s, frames) {
			samples = append(samples, s)
		}
	}
	p.Sample = samples

	p = p.Compact()
	return p.Write(out)
}

func matchSample(s *profile.Sample, frames []string) bool {
	matched := make([]bool, len(frames))
	for _, loc := range s.Location {
		for _, line := range loc.Line {
			for i, f := range frames {
				if line.Function.Name == f {
					matched[i] = true
					break
				}
			}
		}
	}

	for _, m := range matched {
		if !m {
			return false
		}
	}
	return true
}
