# go-tty

go-tty lets Go programs read input directly from a terminal and query its size.

- Read one rune at a time with `ReadRune`, or a line with `ReadString`.
- Use `ReadPassword` to display asterisks as you type, or `ReadPasswordNoEcho` to keep the input hidden.
- Get the terminal's columns and rows with `Size`. `SizePixel` also returns the width and height in pixels when the terminal supports it.

## Usage

```go
tty, err := tty.Open()
if err != nil {
	log.Fatal(err)
}
defer tty.Close()

for {
	r, _, err := tty.ReadRune()
	if err != nil {
		log.Fatal(err)
	}
	// handle key event
}
```

if you are on windows and want to display ANSI colors, use <a href="https://github.com/mattn/go-colorable">go-colorable</a>.

```go
tty, err := tty.Open()
if err != nil {
	log.Fatal(err)
}
defer tty.Close()

out := colorable.NewColorable(tty.Output())

fmt.Fprintln(out, "\x1b[2J")
```

## Installation

```
$ go get github.com/mattn/go-tty/v2
```

## License

MIT

## Author

Yasuhiro Matsumoto (a.k.a mattn)
