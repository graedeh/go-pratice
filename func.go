package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
func pal(s string) string {
	str := []rune(s)
	for i, j := 0, len(str)-1; i < j; i,j = i+1 ,j-1 {
		str[i], str[j] = str[j], str[i]
	}
	return string(str)
}
func HexToDec(hex string) (int64, error) {
	return strconv.ParseInt(hex, 16, 64)
}
func BinToDec(bin string) (int64, error) {
	return strconv.ParseInt(bin, 2, 64)
}
func space(s []string) string {
	return strings.NewReplacer(" ,",","," !","!").Replace(strings.Join(s, " "))
}
func aoran(s string)string {
	if s == "honest" || 
	s[0]=='a' ||s[0]=='e' ||s[0]=='i' ||s[0]=='o' ||s[0]=='u' {
		return "an"
	}
	return "a"
}
func fix(s string) string {
	text := strings.Fields(s)
	for i := range text {
		if text[i]=="an" {
			text[i]="a"
		} else if text[i]=="a" {
			text[i]="an"
		}
	}
	return strings.Join(text, " ")
}
func capfirst(word []string, n int) []string {
	for i := n; i < len(word); i++ {
		word[0]= strings.ToUpper(word[0])
		word[i] = strings.ToLower(word[i])
	}
	return word
}
func SingleQuote(s string) string {
	return "'" + strings.TrimSpace(strings.Trim(s, "'" )) + "'"
}
func count(s string) map[string]int {
	words := strings.Fields(s) 
	wordcount := map[string]int{}
	for _, w := range words {
		wordcount[w]++
	}
	for c, w := range wordcount {
		fmt.Println(c, ":", w)
	}
	return wordcount
}
func countchar(s string)map[string]int{
	charcount := make(map[rune]int)
	for _, ch := range s {
		if ch != ' ' {
			charcount[ch]++
		}
	}
	for ch, count := range charcount {
		fmt.Println(string(ch), count)
	}
	return count("go go go exercise")
}

func ReadFile(input string)string {
	data, err := os.ReadFile(input)
	if err != nil {
		return "error reading file"
	}
	return string(data)
}
func processText(text string) string {
	words := strings.Fields(text)
	var result []string

	for _, word := range words {
		if word == "(up)" {
			if len(result) > 0 {
				result[len(result)-1] = strings.ToUpper(result[len(result)-1])
			}
		} else {
			result = append(result, word)
		}
	}

	return strings.Join(result, " ")
}



func main() {
	fmt.Println(pal("racecar"))
	fmt.Println(HexToDec("FF"))
	fmt.Println(HexToDec("1E"))
	fmt.Println(BinToDec("10"))
	fmt.Println(BinToDec("1011"))
	fmt.Println(space([]string{"hello","","world","","!"}))
	fmt.Println(aoran("horse"))
	fmt.Println(aoran("book"))
	fmt.Println(aoran("egg"))
	fmt.Println(aoran("apple"))
	fmt.Println(fix("there it was. a amazing rock. an book. a egg"))
	fmt.Println(capfirst([]string{"grace", "is", "a", "girl"}, 1))
	fmt.Println(SingleQuote("' hello, word !"))
	fmt.Println(count(ReadFile("result.txt")))
	fmt.Println(countchar(ReadFile("result.txt")))
	fmt.Println(processText("go, is fun (up)"))
}