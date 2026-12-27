package logx

import (
    "fmt"
    "os"
)

const (
    reset  = "\x1b[0m"
    green  = "\x1b[32m"
    yellow = "\x1b[33m"
    red    = "\x1b[31m"
    bold   = "\x1b[1m"
)

func Info(format string, args ...any) {
    fmt.Fprintf(os.Stdout, green+"INFO"+reset+": "+format+"\n", args...)
}
func Warn(format string, args ...any) {
    fmt.Fprintf(os.Stdout, yellow+"WARN"+reset+": "+format+"\n", args...)
}
func Error(format string, args ...any) {
    fmt.Fprintf(os.Stderr, red+"ERROR"+reset+": "+format+"\n", args...)
}
func Section(title string) {
    fmt.Println(bold + "===========================================================================" + reset)
    fmt.Printf(bold+" [%s]"+reset+"\n", title)
}
func Line(format string, args ...any) { fmt.Printf(" "+format+"\n", args...) }
func EndSection() {
    fmt.Println(bold + "===========================================================================" + reset)
}
