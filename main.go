package main

import (
	"fmt"
	"strconv"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

// *** MUST change this to your local full path!!!
var fileFullPath = "file:///Users/js/code/test/go/rodElementXCheck/test01.html"
// ***

func one(element *rod.Element) {
	var href string

	as := element.MustElements("a")
	for _, s := range as {
		if s.MustText() == "View full playlist" {
			href = *s.MustAttribute("href")
		}
	}
	fmt.Println("  one():href:" + href)
}

func two(element *rod.Element) {
	var href string
	a := element.MustElementX(`//a[text()[normalize-space(.) = "View full playlist"]]`)
	href = *a.MustAttribute("href")
	fmt.Println("  two():href:" + href)
}

func main() {
	ws := launcher.New().Headless(false).MustLaunch()
	browser := rod.New().ControlURL(ws).MustConnect().NoDefaultDevice()
	page := browser.MustPage(fileFullPath)
	if page == nil {
		fmt.Println("page==nil")
	} else {
		page.WaitLoad()
		elements := page.MustElements("span")
		for index, element := range elements {
			fmt.Println("index:" + strconv.Itoa(index))
			one(element)
			two(element)
		}
	}
	fmt.Println("Browser is running. Press Enter to exit...")
	fmt.Scanln() // Wait for "enter" key
}
