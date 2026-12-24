package provider

import "regexp"

var ansiSeq = regexp.MustCompile(`\x1b(\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(\x07|\x1b\\)|[@-Z\\-_])`)

var versionNumber = regexp.MustCompile(`\d+\.\d+`)
