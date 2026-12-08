// Command romanize transliterates text from the command line.
//
//	romanize -s ru-iso9 "Москва"
//	echo "Αθήνα" | romanize            # auto-detect the script
//	romanize -s ar-buckwalter -r ktAb  # reverse
//	romanize -explain -s el-elot743 μπαμπάς
//	romanize -list
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/codinomello/romanize"
	_ "github.com/codinomello/romanize/zh"
)

func main() {
	scheme := flag.String("s", "", "scheme ID (default: auto-detect)")
	reverse := flag.Bool("r", false, "reverse the scheme (Latin → original script)")
	explain := flag.Bool("explain", false, "show which rule produced each output")
	list := flag.Bool("list", false, "list available schemes")
	flag.Parse()

	if *list {
		fmt.Printf("%-16s %-10s %-9s %-6s %s\n", "ID", "SCRIPT", "STATUS", "REV", "NAME")
		for _, i := range romanize.Schemes() {
			fmt.Printf("%-16s %-10s %-9s %-6v %s\n", i.ID, i.Script, i.Status, i.Reversible, i.Name)
		}
		return
	}

	var lines []string
	if flag.NArg() > 0 {
		lines = []string{strings.Join(flag.Args(), " ")}
	} else {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		if err := sc.Err(); err != nil {
			return
		}
	}

	for _, line := range lines {
		id := *scheme
		if id == "" {
			id = romanize.DefaultScheme[romanize.Detect(line)]
			if id == "" {
				fmt.Println(line)
				continue
			}
		}
		t, err := romanize.Get(id)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if *reverse {
			if t, err = t.Reverse(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		}
		if *explain {
			for _, s := range t.Explain(line) {
				fmt.Printf("%-6s → %-6s %s\n", s.Source, s.Output, s.Rule)
			}
			continue
		}
		fmt.Println(t.Transliterate(line))
	}
}
