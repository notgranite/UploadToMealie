package UploadToMealie

import (
	"UploadToMealie/internal/color"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func flagExsits(name string) bool {
	exists := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			exists = true
		}
	})
	return exists
}

func ParseCommandLine() {
	argLength := len(os.Args)

	if argLength == 1 {
		printUsage()
		return
	}

	currentSettings, err := readConfig()
	if err != nil {
		currentSettings = &settings{}
	}
	if currentSettings.Urls == nil {
		currentSettings.Urls = []string{}
	}

	switch os.Args[1] {
	case "--setup":
		if argLength != 5 {
			fmt.Println("invalid argument length")
			return
		}
		currentSettings.BaseUrl = os.Args[2]
		currentSettings.Email = strings.Replace(os.Args[3], "@", "%40", -1)
		currentSettings.Passwd = os.Args[4]
		writeConfig(currentSettings)
		break
	case "--url":
		if argLength == 2 {
			currentSettings, _ := readConfig()
			fmt.Println(currentSettings.Urls)
			return
		}
		if argLength >= 4 {
			if os.Args[2] == "add" {
				for i := 3; i < argLength; i++ {
					currentSettings.Urls = append(currentSettings.Urls, os.Args[i])
				}
				writeConfig(currentSettings)
			} else {
				fmt.Print("unknown command. add expected")
			}
		}
		break
	case "--upload":

		dryRun := false

		switch argLength {
		case 3:
			break
		case 4:
			dryRun = true
		default:
			fmt.Println("invalid arugment count")
			return
		}

		authString, err := authenticate(currentSettings)
		if err != nil {
			fmt.Println(color.Red, "failed to authenticate:", err, color.Reset)
			return
		}
		bookmarkChannel := make(chan string, 150)
		filteredUrls := make(chan string, 150)

		go parseBookmarks(os.Args[2], bookmarkChannel, currentSettings.Urls)
		go filterRecipes(bookmarkChannel, currentSettings, authString, filteredUrls)

		if !dryRun {
			sendUrls(authString, currentSettings, filteredUrls)
		} else {
			for v := range filteredUrls {
				fmt.Println(v)
			}
		}

		break
	case "--help":
		printUsage()
		break
	default:
		fmt.Println("invalid option ", os.Args[1])
		printUsage()
		break
	}
}

func parseBookmarks(bookmarkFile string, urls chan string, regex []string) {
	defer close(urls)

	_, err := os.Stat(bookmarkFile)
	if err != nil {
		fmt.Println(err)
		return
	}

	data, err := os.ReadFile(bookmarkFile)

	if err != nil {
		fmt.Println(err)
		return
	}

	for _, reg := range regex {
		compiledRegex, err := regexp.Compile(reg)
		if err != nil {
			fmt.Println(color.Red + "invalid regex: " + reg + color.Reset)
			continue
		}
		results := compiledRegex.FindAllString(string(data), -1)

		for _, value := range results {
			urls <- value
		}
	}
}

func printUsage() {
	fmt.Println("upload urls to recepies to mealie")
	fmt.Println("  --upload  <file>                      upload all matched urls from the file to mealie")
	fmt.Println("  --setup   <url> <email> <password>    initial setup")
	fmt.Println("  --url     [add] <regex>               add new urls to parse")
	fmt.Println("  --help                                show this text")
}
