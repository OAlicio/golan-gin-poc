package main

import (
	"fmt"
	"net/http"
	"io"
)

func main() {

	url := "http://localhost:8080/videos"

	req, _ := http.NewRequest("GET", url, nil)

	req.Header.Add("Authorization", "Basic b2ZldmVyZWk6dHV0b3JpYWxz")

	res, _ := http.DefaultClient.Do(req)

	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	fmt.Println(res)
	fmt.Println(string(body))

}
