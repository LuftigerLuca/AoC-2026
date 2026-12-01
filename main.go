package main

import "os"

func main() {
	Call("1", os.Getenv("AOC_SESSION"))
}
