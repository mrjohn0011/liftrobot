package main

// #cgo darwin LDFLAGS: -L/opt/homebrew/lib -ltbb
// #cgo linux LDFLAGS: -ltbb
import "C"
