package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode"

	log "github.com/sirupsen/logrus"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

func checkAndPanic(message string, err error) {
	if err != nil {
		signalHealthCheck(FAIL)
		log.Errorf("%s", message)
		log.Panic(err)
	}
}

func getJSON(url string, target interface{}, headers map[string]string) error {
	req, err := http.NewRequest("GET", url, nil)
	checkAndPanic("Error with creating new GET request", err)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := httpClient.Do(req)
	checkAndPanic("Error with performing GET request", err)
	defer res.Body.Close()
	return json.NewDecoder(res.Body).Decode(target)
}

func cleanString(unclean string) string {
	clean := strings.Map(func(r rune) rune {
		// Preserve whitespace boundaries, even for vertical tabs and form feeds.
		if unicode.IsSpace(r) {
			return ' '
		}
		// Drop only the remaining characters forbidden by XML 1.0.
		if r < 0x20 || r == '\ufffe' || r == '\uffff' {
			return -1
		}
		return r
	}, unclean)
	return strings.Join(strings.Fields(clean), " ")
}
