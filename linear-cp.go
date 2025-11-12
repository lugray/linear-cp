package main

import (
	"bytes"
	"fmt"
	"regexp"
	"time"

	"github.com/atotto/clipboard"
)

var (
	linearIssueURL = regexp.MustCompile(`https://linear\.app/[\w-]+/issue/([\w-]+)/[\w-]+`)
)

func main() {
	previousContent := getClipboard()
	for {
		currentContent := getClipboard()
		if !bytes.Equal(previousContent, currentContent) {
			strContent := string(currentContent)
			matches := linearIssueURL.FindStringSubmatch(strContent)
			if len(matches) > 0 {
				url := matches[0]
				issueID := matches[1]
				link := fmt.Sprintf("[%s](%s)", issueID, url)
				setClipboard(link)
				currentContent = getClipboard()
			}
			previousContent = currentContent
		}
		time.Sleep(time.Second)
	}
}

func getClipboard() []byte {
	text, err := clipboard.ReadAll()
	if err != nil {
		panic(err)
	}

	return []byte(text)
}

func setClipboard(text string) {
	if err := clipboard.WriteAll(text); err != nil {
		panic(err)
	}
}
