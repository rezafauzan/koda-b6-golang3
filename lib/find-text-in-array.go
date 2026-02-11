package lib

import "strings"

func FindTextArray(data []string, keyword string) []string{
	filteredName := []string{}
	for x := range len(data) {
		if(strings.Contains(strings.ToLower(data[x]), strings.ToLower(keyword))){
			filteredName = append(filteredName, data[x])
		}
	}

	return filteredName
}