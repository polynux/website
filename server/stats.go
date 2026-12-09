package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"text/tabwriter"
	"time"
)

const statsTop = 10

// runStats implements "polynux-site stats [-days N] [-data DIR]".
func runStats(args []string, out io.Writer, now time.Time) error {
	defData := os.Getenv("DATA_DIR")
	if defData == "" {
		defData = "./data"
	}
	flags := flag.NewFlagSet("stats", flag.ContinueOnError)
	days := flags.Int("days", 30, "number of days to report, today included")
	data := flags.String("data", defData, "data directory (holds analytics/)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *days < 1 {
		return errors.New("-days must be at least 1")
	}

	var views, visitors int
	pages, refs, langs, devices := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	today := now.UTC()
	first := today.AddDate(0, 0, -(*days - 1)).Format("2006-01-02")
	for i := *days - 1; i >= 0; i-- {
		day := today.AddDate(0, 0, -i).Format("2006-01-02")
		f, err := os.Open(filepath.Join(*data, "analytics", day+".jsonl"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		seen := map[string]bool{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var v pageView
			if json.Unmarshal(sc.Bytes(), &v) != nil {
				continue
			}
			views++
			seen[v.Visitor] = true
			pages[v.Path]++
			if v.Ref != "" {
				refs[v.Ref]++
			}
			langs[v.Lang]++
			devices[v.Device]++
		}
		f.Close()
		if err := sc.Err(); err != nil {
			return err
		}
		visitors += len(seen)
	}

	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "Période\t%s → %s (%d jours)\n", first, today.Format("2006-01-02"), *days)
	fmt.Fprintf(tw, "Pages vues\t%d\n", views)
	fmt.Fprintf(tw, "Visiteurs uniques\t%d\t(distincts par jour, additionnés)\n", visitors)
	section := func(title string, counts map[string]int, share bool) {
		fmt.Fprintf(tw, "\n%s\n", title)
		keys := topKeys(counts)
		if len(keys) == 0 {
			fmt.Fprintln(tw, "  (aucun)")
		}
		for _, k := range keys {
			if share {
				fmt.Fprintf(tw, "  %s\t%d\t%d %%\n", k, counts[k], counts[k]*100/views)
			} else {
				fmt.Fprintf(tw, "  %s\t%d\n", k, counts[k])
			}
		}
	}
	section("Pages les plus vues", pages, false)
	section("Sites référents", refs, false)
	section("Langue", langs, true)
	section("Appareil", devices, true)
	return tw.Flush()
}

// topKeys returns up to statsTop keys, most counted first.
func topKeys(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > statsTop {
		keys = keys[:statsTop]
	}
	return keys
}
