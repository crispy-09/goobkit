// goobtheme: look at and change the suite theme from a terminal (development and scripts).
//
//	goobtheme folder                      the shared config folder in use
//	goobtheme get                         the state, as an app sees it
//	goobtheme set key=value …             appearance=dark source=custom custom=#3a6ea5 tint=false
//	goobtheme watch [-resolve]            print the state on every change, with the time in ms
//	goobtheme inputs                      this system's accent colour, wallpaper and its seed (read only)
//	goobtheme seed <picture>              the seed colour of a picture
//
// Built with -tags goobdev, GOOB_CONFIG_DIR replaces the folder (development setting); without the tag it is ignored.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"goobkit/theme"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "folder":
		d, err := theme.Folder()
		check(err)
		fmt.Println(d)
	case "get":
		st, err := theme.NewStore()
		check(err)
		print(st.State())
	case "set":
		st, err := theme.NewStore()
		check(err)
		var c theme.Change
		for _, kv := range os.Args[2:] {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				usage()
			}
			switch k {
			case "appearance":
				c.Appearance = &v
			case "source":
				c.Source = &v
			case "custom":
				c.Custom = &v
			case "tint":
				b, err := strconv.ParseBool(v)
				check(err)
				c.Tint = &b
			default:
				usage()
			}
		}
		fmt.Fprintf(os.Stderr, "%d set\n", time.Now().UnixMilli())
		s := theme.NewService(theme.Options{Dir: st.Dir, NoResolve: true})
		check(s.Set(c))
		theme.Shutdown(s)
	case "watch":
		resolve := len(os.Args) > 2 && os.Args[2] == "-resolve"
		s := theme.NewService(theme.Options{NoResolve: !resolve, OnChange: func(st theme.State) {
			fmt.Printf("%d ", time.Now().UnixMilli())
			print(st)
		}})
		fmt.Printf("%d ", time.Now().UnixMilli())
		print(s.Get())
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt)
		<-ch
		theme.Shutdown(s)
	case "inputs":
		in := theme.SystemInputs()
		a, ok := in.Accent()
		fmt.Printf("accent:    %s %v\n", a, ok)
		p, ok := in.Wallpaper()
		fmt.Printf("wallpaper: %s %v\n", p, ok)
		if ok {
			t := time.Now()
			seed, ok := in.WallpaperSeed(p)
			fmt.Printf("seed:      %s %v (%v)\n", seed, ok, time.Since(t).Round(time.Millisecond))
		}
	case "seed":
		if len(os.Args) < 3 {
			usage()
		}
		t := time.Now()
		seed, ok := theme.SystemInputs().WallpaperSeed(os.Args[2])
		fmt.Printf("%s %v (%v)\n", seed, ok, time.Since(t).Round(time.Millisecond))
	default:
		usage()
	}
}

func print(v any) {
	b, _ := json.Marshal(v)
	fmt.Println(string(b))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: goobtheme folder | get | set key=value… | watch [-resolve] | inputs | seed <picture>")
	os.Exit(2)
}
