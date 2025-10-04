package main

import (
	"fmt"
	"log"
	"os"
)

// Defines as an InputOutput Reader to read from stdin
type FooReader struct{}
type FooWriter struct{}

// Reads data from stdin
func (fooReader *FooReader) Read(b []byte) (int, error) {
	fmt.Printf("in >")
	return os.Stdin.Read(b)
}

// Foowriter define as an InputOutput writer to write from stdout
func (fooWriter *FooWriter) Write(b []byte) (int, error) {
	fmt.Print("out >")
	return os.Stdout.Write(b)
}

func InputOutput() {
	//instantiate reader and writer
	var (
		reader FooReader
		writer FooWriter
	)
	//creating buffer to hold input and output
	input := make([]byte, 4096)
	s, err := reader.Read(input)
	if err != nil {
		log.Fatalln("Unable to read Data")
	}
	fmt.Printf("Reading %d bytes from stdin\n", s)
	//Use writer to write output
	s, err = writer.Write(input)
	if err != nil {
		log.Fatalln("Unable to Write Data")
	}
	fmt.Printf("Wrote %d bytes from stdout\n", s)
}
