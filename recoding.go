/*package main

import (
	"fmt"
	"strconv"
)

func HexTodec(hexstr string) (int64, error) {
	dec, err := strconv.ParseInt(hexstr, 16, 64)
	if err != nil {
		return 0, err
	}
	return dec, nil
}
func main() {
	fmt.Println(HexTodec("FF"))
	fmt.Println(HexTodec("1E"))
}
*/

/*package main

import (
	"fmt"
	"strconv"
)

func BinToDec(binstr string) (int64, error) {
	dec, err := strconv.ParseInt(binstr, 2, 64)
	if err != nil {
		return 0, err
	}
	return dec, nil
}
func main() {
	fmt.Println(BinToDec("10"))
	fmt.Println(BinToDec("1011"))
}
*/

/*package main

import (
	"fmt"
	"strings"
)

func CapFirstWord(word []string, n int) []string {
	for i := n; i < len(word); i++ {
		word[0] = strings.ToUpper(word[0])
		word[i] = strings.ToLower(word[i])
	}
	return word
}
func main() {
	fmt.Println(CapFirstWord([]string{"grace", "is", "a", "girl"}, 1))
}
*/

/*package main

import (
	"fmt"
	"strings"
)

func cap(s []string, n int) []string {
	for i := len(s)-n; i < len(s); i++ {
		s[i] = strings.ToUpper(s[i])
	}
	return s
}
func main() {
	fmt.Println(cap([]string{"grace", "is", "a", "girl"}, 1))
}
*/

/*package main

import (
	"fmt"
)
func AorAN(s string)string {
	if s == "honest" ||
	s[0]=='a' ||s[0]=='e' ||s[0]=='i' ||s[0]=='o' ||s[0]=='u' ||
	s[0]=='A' ||s[0]=='E' ||s[0]=='I' ||s[0]=='O' ||s[0]=='U' {
		return "AN"
	}
	return  "A"
}
func main() {
	fmt.Println(AorAN("honest"))
	fmt.Println(AorAN("book"))
	fmt.Println(AorAN("Egg"))
}
*/

/*package main

import (
	"fmt"
	"strings"
)
func FixAticle(s string) string {
	sSlice := strings.Fields(s)
	for i := range sSlice {
		if sSlice[i] == "an" {
			sSlice[i] = "a"
		} else if sSlice[i] == "a" {
			sSlice[i] = "an"
		}
	}
	return strings.Join(sSlice, " ")
}
func main() {
	fmt.Println(FixAticle("there it was. a honest man. a egg"))
}
*/

/*package main

import (
	"fmt"
	"strings"
)
func checks(s string) bool {
	if strings.ContainsAny(s, ",./;'") {
		return true
	}
	return false
}
func main() {
	fmt.Println(checks("grace"))
	fmt.Println(checks("/coding"))
	fmt.Println(checks(".book"))
}
*/

/*package main

import (
	"fmt"
	"strings"
)

func h(s string) string {
	return strings.ToLower(s[:11])
}
func main() {
	fmt.Println(h("hello, word"))
}
*/

/*package main

import "fmt"

func main() {
	var (
		sum1 = "grace" + " " + "edeh" + " " + "is" + " " + "learning" +  "," + ""
		sum2 = "August" + " " + "22" + " " + "is" + " " + "her" + " " + "birthday"
	)
	fmt.Println(sum1)
	fmt.Println(sum2)
}
*/

/*package main 

import "fmt"

func main() {
	x := 20 
	y := 30 
	if x < y {
		fmt.Println("x is less than y")
	}
}
*/

/*package main 

import "fmt"

func main() {
	grace := 5 
	if (grace < 7) {
		fmt.Println("BITCH")
	}else{
		fmt.Println("COOL")
	}
}
	*/

/*package main 

import "fmt"

func main() {
	name := 2 
	switch name {
	case 1, 3,5:
		fmt.Println("odd weekday")
	case 2,4: 
	fmt.Println("even weekday")	
	case 6, 7 :
		fmt.Println("weekend")
	default:
		fmt.Println("invalid weekend")	
	}
}
	*/

/*package main

import "fmt"

func main() {
	for i:=0; i < 5; i++ {
		if i == 3 {
			break
		}
   fmt.Println(i)
	}
}

package main

import (
	"strings"
	"regexp"
)
func punc(word string) string {
	grace := regexp.MustCompile(`\s([,.?;:'!])`)
	word = grace.ReplaceAllString(word,"$1")

	grace2 := regexp.MustCompile(`([,.?;:'!]+)([^\s+,.?;:'!])`)
	word = grace2.ReplaceAllString(word,"$1 $2")
	return  word 
}
func quote(text string) string {
	part := strings.Split(text,"'")
	for i := 0; i < len(part); i++ {
		if i % 2 == 1 {
			part[i] = strings.TrimSpace(part[i])
		}
	}
	book := strings.Join(part,"'")
	cat := strings.Split(book,`"`)
	for i := 0; i < len(cat);i++ {
		if i % 2 == 1 {
			cat[i] = strings.TrimSpace(cat[i])
		}
	}
	return  strings.TrimSpace(strings.Join(strings.Fields(strings.Join(cat,`"`))," "))
}
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: go run . \text\"")
		return
	}
	input := os.Args[1]
	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error reading file", err)
		return
	}
	Accimap := make(map[rune][]string)
	line := strings.Split(string(data), "\n")
	char := rune(32)
	for i := 0; i < len(line); i += 9 {
		if i+8 >= len(line) {
			break
		}
		Accimap[char] = line[i : i+8]
		char++
	}

	var text string

	for row := 0; row < 8; row++ {
		for _, ch := range text {
			if art, ok := Accimap[ch]; ok {
				fmt.Print(art[row])
			}
			fmt.Println()
		}
	}
	fmt.Println("input", Accimap, input)
	fmt.Println("file loaded sucessfully", len(data))
	//fmt.Print(Accimap['A'])
}
