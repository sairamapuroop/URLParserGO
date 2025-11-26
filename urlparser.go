package main

import "strings"

func UrlParser(url string) (result []string) {
	// "https://www.google.com/search?q=go+language"
	value := strings.Split(url, ":")
	scheme := value[0]
	value2 := strings.Split(value[1], "//")
	// value2[0] -> "//"   value2[1] -> "www.google.com/search?q=go+language#temp"
	value3 := strings.Split(value2[1], "/")
	// value3[0] => "www.google.com"     value3[1] -> "search?q=go+language#temp"
	authority := value3[0]
	value4 := strings.Split(value3[1], "?")
	// value4[0] -> "search"   value4[1] -> "q=go+language#temp"
	path := "/" + value4[0]
	value5 := strings.Split(value4[1], "#")
	queryString := value5[0]
	fragment := value5[1]
	result = append(result, scheme, authority, path, queryString, fragment)
	return result
}
