# Single File Window Intercept (Go + WebView2)

This is a small proof-of-concept in Go that demonstrates how to intercept `window.open()` calls and links with `target="_blank"` from a main window, opening child windows as separate processes. Each child window is fully independent and won’t block the main window.

---

## Features

* Intercept `window.open()` in the main window.
* Intercept links with `target="_blank"`.
* Child windows run as separate processes, so closing them won’t freeze the main window.
* Entire setup in a single Go file for easy testing and experimentation.

---

## Requirements

* Go 1.21+ (or your current Go version).
* WebView2 runtime installed (Edge Chromium required).

---

## How to Run

1. Clone or download the project.
2. Run the main program:

```bash
go run main.go
```

3. A window will open with buttons and links.

   * Clicking a button or link opens a child window as a separate process.
   * The main window stays active regardless of what happens to child windows.

---

## How it Works

1. The program checks if it receives JSON arguments.

   * If yes, it runs as a child window.
   * If not, it starts the main window.
2. In the main window, `window.open()` and links with `_blank` are intercepted and sent to Go using a `Bind` function.
3. Go launches a new process of the same binary with arguments containing the child’s URL and name.
4. Each child window is independent and runs its own WebView2 instance.

---

## Notes

* This is a proof-of-concept, mostly useful to show how multi-window intercept could work in frameworks like Wails.
* Communication between main and child windows (like `postMessage`) can be added via sockets, HTTP, or IPC if needed.

---

## Example

Open the main window, click:

* `Open Child Window` → opens `https://example.com` in a child.
* `Link target='_blank'` → opens `https://example.org` in a child.

Closing the child windows doesn’t affect the main window.
