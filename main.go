package filesystemhtml

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	const (
		HELP = `
-h      this help
-d      directory to watch`
	)
	args := os.Args[1:len(os.Args)]

	FSDir = "./"
	for i, a := range args {
		switch a {
		case "-h":
			fmt.Print(HELP)
			os.Exit(0)
		case "-d":
			if i+1 >= len(args) {
				log.Fatalln("-d requires an argument")
			}
			FSDir = args[i+1]
		}
	}

	abs, err := filepath.Abs(FSDir)
	if err != nil {
		log.Fatalln(err)
	}
	AbsPath = abs + "/"

	done := make(chan struct{})
	go WatchFS(done)
	<-done

	fmt.Println("html")
	fmt.Println(FSResponse.GetHTML())
	fmt.Println("js")
	fmt.Println(FSResponse.GetJS())
}
