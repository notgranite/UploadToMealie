package UploadToMealie

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"UploadToMealie/internal/color"
)

func sendUrls(authorizationString string, s *settings, urlsToUpload chan string) {

	apiUrl := s.BaseUrl + "/recipes/create-url"

	var wg sync.WaitGroup
	urlsHandled, urlsUploaded := 0, 0

	for uploadUrl := range urlsToUpload {

		wg.Add(1)
		go func(endpoint string, toUpload string, auth string) {

			defer wg.Done()

			data := []byte(`{"url":"` + toUpload + `"}`)
			reader := bytes.NewReader(data)
			request, err := http.NewRequest(http.MethodPost, endpoint, reader)

			if err != nil {
				fmt.Println("could not upload '" + toUpload + "' " + err.Error())
				return
			}

			request.Header.Add("accept", "application/json")
			request.Header.Add("Authorization", auth)
			request.Header.Add("Content-Type", "application/json")

			client := &http.Client{}
			response, err := client.Do(request)
			if err != nil {
				fmt.Println("could not upload '" + toUpload + "' " + err.Error())
				return
			}

			switch response.StatusCode {
			case 201:
				fmt.Println(color.Green + "new: " + toUpload + color.Reset)
				urlsUploaded++
				break
			case 402:
				fmt.Println(color.Red + "failed: " + toUpload + color.Reset)
				break
			case 500:
				fmt.Println(color.Gray + "already exists: " + toUpload + color.Reset)
				break
			default:
				fmt.Println(color.Red + "failed (" + response.Status + "):" + toUpload + color.Reset)
				break
			}
		}(apiUrl, uploadUrl, authorizationString)
		urlsHandled++
	}

	wg.Wait()
	fmt.Printf("found %d urls (%d uploaded)\n", urlsHandled, urlsUploaded)
	return
}

func filterRecipes(parsedUrls chan string, s *settings, authorizationString string, filteredUrls chan string) {

	defer close(filteredUrls)

	for url := range parsedUrls {

		currentPage := 1
		data, err := doRecipeRequest(url, authorizationString, s, currentPage)
		if err != nil {
			continue
		}

		type ResponseStruct struct {
			Page        int
			Total       int
			Total_pages int
			Items       []struct {
				Id     string
				OrgURL string
			}
		}
		var unmarshal ResponseStruct
		json.Unmarshal(data, &unmarshal)

		exists := false

		for !exists {
			for _, v := range unmarshal.Items {
				if v.OrgURL == url {
					exists = true
					break
				}
			}
			if exists {
				break
			}
			if currentPage != unmarshal.Total_pages && unmarshal.Total > 0 {
				currentPage++
				data, err = doRecipeRequest(url, authorizationString, s, currentPage)
				if err != nil {
					break
				}
				json.Unmarshal(data, &unmarshal)
			} else {
				break
			}

		}
		if !exists {
			if isUrlParsable(&url, s, &authorizationString) {
				filteredUrls <- url
			}
		}
	}
}

func isUrlParsable(url *string, s *settings, authorizationString *string) bool {

	reader := bytes.NewReader([]byte(""))
	request, err := http.NewRequest(http.MethodPost, s.BaseUrl+"/recipes/test-scrape-url", reader)
	if err != nil {
		log.Default().Println(err.Error())
		return false
	}
	client := http.Client{}

	response, err := client.Do(request)

	if err != nil {
		log.Default().Println(err.Error())
		return false
	} else if response.StatusCode != http.StatusOK {
		log.Default().Println("response failed with code " + response.Status)
		return false
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		log.Default().Println(err.Error())
		return false
	}
	responseText := string(data)
	return !strings.Contains(responseText, "unable")

}

func doRecipeRequest(url string, authorizationString string, s *settings, pageNumber int) (data []byte, err error) {
	reader := bytes.NewReader([]byte(""))
	splitUrl := strings.Split(url, "/")
	name := splitUrl[len(splitUrl)-1]
	replaceUmlauts(&name)

	param := "?page=" + fmt.Sprintf("%d", pageNumber) +
		"&perPage=100&orderDirection=desc&requireAllCategories=false&requireAllTags=false&requireAllTools=false&requireAllFoods=false&search=" + name
	request, err := http.NewRequest(http.MethodGet, s.BaseUrl+"/recipes"+param, reader)

	if err != nil {
		log.Fatal(err)
		return
	}

	request.Header.Add("Authorization", authorizationString)
	request.Header.Add("Acccept", "application/json")

	client := &http.Client{}
	response, err := client.Do(request)

	if err != nil {
		log.Fatal(err)
		return
	}
	if response.StatusCode != http.StatusOK {
		log.Fatal(err)
		return
	}

	data, err = io.ReadAll(response.Body)

	if err != nil {
		log.Fatal(err)
	}
	return
}

func replaceUmlauts(word *string) {

	match := []string{"ae", "oe", "ue"}

	for _, v := range match {
		*word = strings.ReplaceAll(*word, v, "*")
	}

}

/*requests a token to access the api and returns the value for the Authorization header*/
func authenticate(s *settings) (string, error) {
	url := s.BaseUrl + "/auth/token"
	data := []byte(`rant_type=&username=` + s.Email + `&password=` + s.Passwd + `&scope=&client_id=&client_secret=`)
	reader := bytes.NewReader(data)

	request, err := http.NewRequest(http.MethodPost, url, reader)

	if err != nil {
		return "", err
	}

	request.Header.Add("accept", "application/json")
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}

	response, err := client.Do(request)
	if err != nil {
		return "", err
	}

	bytes, _ := io.ReadAll(response.Body)

	type tokens struct {
		Access_token string
		Token_type   string
	}

	var t tokens
	json.Unmarshal(bytes, &t)

	authMethod := t.Token_type + " " + t.Access_token
	return authMethod, nil
}
