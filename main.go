package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/jchv/go-webview2"
)

type ChildArgs struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func main() {
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "{") {
		runChild(os.Args[1])
		return
	}

	mainWindow := webview2.New(true)
	if mainWindow == nil {
		log.Fatal("Failed to start WebView2")
	}

	mainWindow.SetTitle("Main Window")
	mainWindow.SetSize(800, 600, webview2.HintNone)

	mainWindow.Init(`
		window.open = (url, name) => {
			window.notifyNewWindow(url, name || "child");
			return null;
		};
		document.addEventListener('click', e => {
			const target = e.target.closest('a');
			if (target && target.target === '_blank') {
				e.preventDefault();
				window.notifyNewWindow(target.href, "child");
			}
		}, true);
	`)

	mainWindow.Bind("notifyNewWindow", func(url string, name string) {
		fmt.Println("Opening child window:", name, url)
		args, _ := json.Marshal(ChildArgs{Name: name, URL: url})
		cmd := exec.Command(os.Args[0], string(args))
		if err := cmd.Start(); err != nil {
			log.Println("Failed to start child process:", err)
		}
	})

	mainWindow.Navigate("data:text/html," + `
		<html>
			<body style="font-family: sans-serif; padding: 20px;">
				<h2>Single File Window Intercept</h2>
				<button onclick="window.open('https://example.com', 'child1')">Open Child Window</button>
				<br><br>
				<a href="https://example.org" target="_blank">Link target='_blank'</a>
			</body>
		</html>
	`)

	fmt.Println("Main window running...")
	mainWindow.Run()
}

func runChild(arg string) {
	var args ChildArgs
	if err := json.Unmarshal([]byte(arg), &args); err != nil {
		log.Fatal("Invalid child args:", err)
	}

	child := webview2.New(true)
	if child == nil {
		log.Fatal("Failed to start WebView2 child")
	}

	child.SetTitle("Child - " + args.Name)
	child.SetSize(600, 400, webview2.HintNone)
	child.Navigate(args.URL)

	fmt.Println("Child window running:", args.Name)
	child.Run()
	fmt.Println("Child window closed:", args.Name)
}
