#!/bin/bash
find . -name '*.go' | entr -r go run main.go
