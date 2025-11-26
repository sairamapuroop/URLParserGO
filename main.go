package main

import "fmt"

func main() {
	// url := "https://www.google.com/search?q=go+language#temp"
	var url string
	fmt.Printf("paste the url : ")
	fmt.Scanln(&url)
	result := UrlParser(url)
	// scheme, authority, path, queryString
	fmt.Println("The final parsed url value is : ")
	for idx, val := range result {
		switch idx {
		case 0:
			fmt.Println("scheme:      ", val)
		case 1:
			fmt.Println("authority:   ", val)
		case 2:
			fmt.Println("path:        ", val)
		case 3:
			fmt.Println("queryString: ", val)
		case 4:
			fmt.Println("fragment:    ", val)
		}
	}
}
