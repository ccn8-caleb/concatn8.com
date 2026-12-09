// Command concatn8 builds the concatn8.com static site.
//
//	go run . build            # production build into ./dist
//	go run . serve            # dev server with drafts and live reload on :8080
//	go run . profile -out DIR # GitHub profile README and images, into a checkout of ccn8-caleb/ccn8-caleb
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ccn8-caleb/concatn8.com/internal/profile"
	"github.com/ccn8-caleb/concatn8.com/internal/site"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
	}

	switch cmd := os.Args[1]; cmd {
	case "build":
		fs := flag.NewFlagSet("build", flag.ExitOnError)
		opt := commonFlags(fs, "dist", false)
		fs.Parse(os.Args[2:])
		if err := site.Build(*opt); err != nil {
			log.Fatal(err)
		}
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		opt := commonFlags(fs, ".cache/dev", true)
		addr := fs.String("addr", "localhost:8080", "listen address")
		fs.Parse(os.Args[2:])
		if err := site.Serve(*opt, *addr); err != nil {
			log.Fatal(err)
		}
	case "profile":
		fs := flag.NewFlagSet("profile", flag.ExitOnError)
		root := fs.String("root", ".", "project root (content/)")
		out := fs.String("out", "", "checkout of the profile repository (ccn8-caleb/ccn8-caleb)")
		fs.Parse(os.Args[2:])
		if *out == "" {
			log.Fatal("profile: -out is required: the profile repository's checkout")
		}
		c, err := site.Load(*root, false, "en")
		if err != nil {
			log.Fatal(err)
		}
		paths, err := profile.Write(c, *out)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("profile: wrote %d files into %s", len(paths), *out)
	default:
		usage()
	}
}

func commonFlags(fs *flag.FlagSet, out string, drafts bool) *site.Options {
	opt := &site.Options{}
	fs.StringVar(&opt.Root, "root", ".", "project root (content/, templates/, static/)")
	fs.StringVar(&opt.Out, "out", out, "output directory")
	fs.BoolVar(&opt.Drafts, "drafts", drafts, "include draft notes and pages")
	fs.BoolVar(&opt.Offline, "offline", false, "skip GitHub API calls (use the cache only)")
	return opt
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: concatn8 build|serve|profile [flags]   (-h for flags)")
	os.Exit(2)
}
