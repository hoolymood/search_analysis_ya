package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"myapp/model"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

//go:embed resources/hello_template
var helloTemplate []byte

type response struct {
	RawData string `json:"rawData"`
}

const (
	postUrl  = "https://searchapi.api.cloud.yandex.net/v2/web/search"
	token    = "" // get it from yandex cloud
	folderId = ""
)

var (
	website string
	city    string
)

func main() {

	hello()

	for {

		var command string
		fmt.Fscan(os.Stdin, &command)

		if command != "start" {
			println("command not found")
			continue
		}

		var path string

		enter("Website domain:", &website)
		enter("Enter path to queries file:", &path)
		enter("Enter city:", &city)

		city = strconv.Itoa(model.GetCodeCity(strings.ToLower(strings.TrimSpace(city))))

		file, queryEx := os.ReadFile(path)
		if queryEx != nil {
			panic(queryEx)
		}

		queries := strings.Split(string(file), "\n")

		fmt.Println("Analyzing search results...")

		for _, query := range queries {
			process(query)
		}

		fmt.Print("The end. Please type 'start' to begin again" + "\n\n\n")

	}
}

func process(query string) {

	fmt.Print(query)
	resp := req("POST", postUrl, body(query, city))
	positions := parse(resp, website)
	fmt.Print("..... ", positions, "\n")
}

func body(query string, city string) []byte {
	dto := model.From(query, folderId, city)
	body, err := json.Marshal(dto)
	if err != nil {
		panic("error marsh")
	}

	return body
}

func req(method string, url string, body []byte) []byte {

	r, err2 := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err2 != nil {
		log.Fatalln(err2)
	}

	r.Header.Add("Content-Type", "application/json")
	r.Header.Add("Authorization", "Bearer "+token)

	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSHandshakeTimeout:   20 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
	}
	resp, httpEx := client.Do(r)

	if httpEx != nil {
		panic(httpEx)
	}
	defer resp.Body.Close()

	resultJson := &response{}
	decoderEx := json.NewDecoder(resp.Body).Decode(resultJson)
	if decoderEx != nil {
		panic(decoderEx)
	}

	decodeResp, base64Exception := base64.StdEncoding.DecodeString(resultJson.RawData)
	if base64Exception != nil {
		print(base64Exception)
	}

	return decodeResp

}

func parse(from []byte, target string) []int {

	parseXML := &model.YandexSearch{}
	err := xml.Unmarshal(from, parseXML)
	if err != nil {
		err.Error()
	}

	resp := make([]int, 0)
	for index, value := range parseXML.Response.Results.Grouping.Group {
		if trimAndLowerCase(value.Doc.Domain) == trimAndLowerCase(target) {
			resp = append(resp, index)
		}
	}
	return resp
}

func enter(str string, param *string) {
	fmt.Println(str)
	_, err := fmt.Fscan(os.Stdin, param)
	if err != nil {
		return
	}
	fmt.Println(*param, "[OK]")

}

func trimAndLowerCase(str string) string {
	return strings.TrimSpace(strings.ToLower(str))
}

func hello() {
	fmt.Println(string(helloTemplate))
	fmt.Print("\n\n")
}
