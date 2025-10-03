package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"mygeneratorprime/csvparser"
	"mygeneratorprime/pdf"
	"mygeneratorprime/pirate"
)

func main() {
	modeCli := flag.Bool("cli", false, "")
	modeFile := flag.Bool("file", false, "")
	name := flag.String("name", "", "")
	prime := flag.String("prime", "", "")
	img := flag.String("img", "", "")
	path := flag.String("path", "", "")
	out := flag.String("out", "output", "")
	flag.Parse()

	if *modeCli == *modeFile {
		log.Fatal("choisir -cli ou -file")
	}

	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}

	ps, err := pdf.New(*out)
	if err != nil {
		log.Fatal(err)
	}

	if *modeCli {
		*name = strings.ReplaceAll(*name, " ", "-")
		p, err := pirate.New(*name, *prime, "images/"+*img)
		if err != nil {
			log.Fatal(err)
		}
		if err := ps.Save(*p); err != nil {
			log.Fatal(err)
		}
		return
	}

	rows, err := csvparser.Parse(*path)
	if err != nil {
		log.Fatal(err)
	}

	for _, r := range rows {
		r.Name = strings.ReplaceAll(r.Name, " ", "-")
		p, err := pirate.New(r.Name, r.Prime, "images/"+r.Img)
		if err != nil {
			fmt.Println("erreur pour", r.Name, ":", err)
			continue
		}
		if err := ps.Save(*p); err != nil {
			log.Fatal(err)
		}
	}
}
