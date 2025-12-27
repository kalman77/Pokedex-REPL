package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

func unmarshal[T interface{}](responseData []byte, response *T) (*T, error) {
	err := json.Unmarshal(responseData, response)
	if err != nil {
		return new(T), err
	}

	return response, nil
}

func PokeGet[T interface{}](c *PokeClient, targetUrl string, response *T) (*T, error) {
	if response == nil {
		response = new(T)
	}

	reliable, err := url.Parse(targetUrl)
	if err != nil {
		return response, err
	}

	if val, ok := c.cache.Get(targetUrl); ok {
		return unmarshal(val, response)
	}

	req, err := http.NewRequest("GET", reliable.String(), nil)
	if err != nil {
		return new(T), err
	}

	res, err := c.client.Do(req)

	if err != nil {
		return new(T), err
	}
	defer res.Body.Close()

	responseData, err := io.ReadAll(res.Body)
	if err != nil {
		return new(T), err
	}
	if res.StatusCode != http.StatusOK {
		return new(T), fmt.Errorf("response failed with status code: %d and\nbody: %s\n^", res.StatusCode, responseData)
	}

	c.cache.Add(targetUrl, responseData)
	return unmarshal(responseData, response)
}

func PokeAPIGet(url string) (jsonMap map[string]interface{}, err error) {
	// /* GET request exapmle */
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
		return nil, fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	// fmt.Printf("%s", body)

	m := map[string]interface{}{}
	json.Unmarshal(body, &m)

	return m, nil
}
