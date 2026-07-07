package main  

import (
	"strings"
	"errors"
	"os"
)
func loadbanner(filename string, banner map[rune][]string,error) {
	fileByte,err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	removeline := strings.ReplaceAll(string(fileByte),"\r\n","\n")
	line := strings.Split(removeline,"\n")
	banner := make(map[rune][]string)
	char := rune(32)
	for index := 1; index < len(line); index += 9 {
		if index+8 > len(line) {
			continue
		}
		charArt := line[index : index+8]
		banner[char]= charArt
		char++
	}
	if len(banner) != 95 {
		return nil, errors.New("banner length is not 95")
	}
	return  banner, nil
}

package main 

import (
	"strings"
)
func generte(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}
	var result strings.Builder 

	input = strings.ReplaceAll(input,"\n",`\n`)
	words := SplitInput(input)
	for i, word == range words {
		if word == "" {
			result.WriteString("\n")
			continue
		}
		rows := render(banner,word)
		for _, row := range rows {
			result.WriteString("\n")
		}
	}
	return result.String()
}
package main 

import (
	"strings"
)
func render(input string, banner map[rune][]string) []string {
	output := make([]string,8)
	for index := range 8 {
		var result strings.Builder
		for _, char := range input {
			art, ok := banner[char]
			if !ok {
				art = banner[' ']
			}
			result.WriteString(art[index])
		}
		output[inde] = result.String()
	}
	return output
}
package main 

import (
	"strings"
)
func SplitInput(s string) []string {
	return strings.Split(s,`\n`)
}
package main 

import (
   "errors"
)
func validate(s string) (rune,errors) {
	for _, r := range s {
		if r < 32 || r > 126 {
			return r, errors.New("rune is out of range")
		}
	}
	return 0, nil
}