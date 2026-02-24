// 7.2. Строковый тип данных
// 3.В заданной строке вместо первого символа поставить пробел, а вместо  последнего – точку.
// package main

// import (
// 	"fmt"
// )

// func main() {
// 	s := "Пример"
// 	runes := []rune(s)

// 	if len(runes) > 1 {
// 		runes[0] = ' '
// 		runes[len(runes)-1] = '.'
// 		fmt.Println(string(runes))
// 	} else {
// 		fmt.Println("Строка слишком короткая")
// 	}
// }

// 3.В заданной строке заменить каждую русскую букву символом «*».
// package main

// import (
// 	"fmt"
// 	"unicode"
// )

// func main() {
// 	s := "Привет, Go!"
// 	result := []rune{}

// 	for _, r := range s {
// 		if unicode.In(r, unicode.Cyrillic) { //символдың белгілі бір алфавитке (Unicode диапазонына) жататынын тексеретін функция.
// 			result = append(result, '*')
// 		} else {
// 			result = append(result, r)
// 		}
// 	}

// 	fmt.Println(string(result))
// }

// 3.Заданы две строки. Построить новую строку, состоящую из символов,  которые входят в первую строку, но не входят во вторую.
// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func main() {
// 	s1 := "Пример"
// 	s2 := "ие"
// 	result := []rune{}

// 	for _, r := range s1 {
// 		if !strings.ContainsRune(s2, r) {
// 			result = append(result, r)
// 		}
// 	}

// 	fmt.Println(string(result))
// }

// epam 1esep
// В тексте после буквы Р, если она не последняя в слове, ошибочно напечатана буква А вместо О. Внести исправления в текст.
// package main

// import (
// 	"fmt"
// 	"unicode"
// )

// func main() {
// 	text := "РАбота РА РАботник ПрА Пример"
// 	runes := []rune(text)

// 	for i := 0; i < len(runes)-1; i++ {
// 		if runes[i] == 'Р' && runes[i+1] == 'А' {
// 			if i+1 < len(runes) && unicode.IsLetter(runes[i+1]) {
// 				runes[i+1] = 'О'
// 			}
// 		}
// 	}

// 	fmt.Println(string(runes))
// }

// Найти такое слово в первом предложении, которого нет ни в одном из остальных предложений.
// package main

// import (
// 	"fmt"
// 	"strings"
// 	"unicode"
// )

// func cleanWord(w string) string {
// 	return strings.ToLower(strings.TrimFunc(w, func(r rune) bool {
// 		return !unicode.IsLetter(r) // әріп емес символдарды алып тастаймыз
// 	}))
// }

// func main() {
// 	text := "Первое предложение содержит уникальное слово. Второе предложение общее. Третье предложение тоже общее."

// 	sentences := strings.Split(text, ".")
// 	if len(sentences) < 2 {
// 		fmt.Println("Недостаточно предложений")
// 		return
// 	}

// 	firstSentence := strings.Fields(strings.TrimSpace(sentences[0]))

// 	otherWords := make(map[string]bool)
// 	for _, s := range sentences[1:] {
// 		for _, w := range strings.Fields(strings.TrimSpace(s)) {
// 			otherWords[cleanWord(w)] = true
// 		}
// 	}

// 	for _, w := range firstSentence {
// 		if !otherWords[cleanWord(w)] {
// 			fmt.Println("Уникальное слово:", cleanWord(w))
// 		}
// 	}
// }

// Конфигурация сақтау модулі. map[string]string негізінде конфигурация менеджерін құрып, Get, Set, Exists функцияларын іске асырыңыз.
package main

import (
	"fmt"
)

type ConfigManager struct {
	data map[string]string
}

func NewConfigManager() *ConfigManager {
	return &ConfigManager{
		data: make(map[string]string),
	}
}

func (c *ConfigManager) Set(key, value string) {
	c.data[key] = value
}

func (c *ConfigManager) Get(key string) string {
	return c.data[key]
}

func (c *ConfigManager) Exists(key string) bool {
	_, ok := c.data[key]
	return ok
}

func main() {
	config := NewConfigManager()

	config.Set("username", "Ulbossya")
	config.Set("language", "Go")

	fmt.Println("Username:", config.Get("username"))
	fmt.Println("Language:", config.Get("language"))

	fmt.Println("Has 'password'?", config.Exists("password"))
	fmt.Println("Has 'username'?", config.Exists("username"))
}

// package main

// import (
// 	"encoding/json"
// 	"fmt"
// 	"os"
// 	"time"
// )

// type PR struct {
// 	ID           int
// 	Avtor        string
// 	Ashylgan     time.Time
// 	Jabylgan     *time.Time
// 	Biriktirildi bool
// 	KarauSan     int
// }

// type PREsep struct {
// 	ID           int        `json:"id"`
// 	Avtor        string     `json:"avtor"`
// 	Ashylgan     time.Time  `json:"ashylgan"`
// 	Jabylgan     *time.Time `json:"jabylgan,omitempty"`
// 	Biriktirildi bool       `json:"biriktirildi"`
// 	KarauSan     int        `json:"karau_san"`
// }

// func main() {
// 	now := time.Now()

// 	prTizim := []PR{
// 		{ID: 1, Avtor: "Ulbossya", Ashylgan: now.Add(-72 * time.Hour), Jabylgan: &now, Biriktirildi: true, KarauSan: 4},
// 		{ID: 2, Avtor: "Aruzhan", Ashylgan: now.Add(-48 * time.Hour), Jabylgan: nil, Biriktirildi: false, KarauSan: 2},
// 		{ID: 3, Avtor: "Dias", Ashylgan: now.Add(-36 * time.Hour), Jabylgan: &now, Biriktirildi: true, KarauSan: 5},
// 		{ID: 4, Avtor: "Alina", Ashylgan: now.Add(-12 * time.Hour), Jabylgan: nil, Biriktirildi: false, KarauSan: 1},
// 	}

// 	var esep []PREsep
// 	for _, pr := range prTizim {
// 		esep = append(esep, PREsep{
// 			ID:           pr.ID,
// 			Avtor:        pr.Avtor,
// 			Ashylgan:     pr.Ashylgan,
// 			Jabylgan:     pr.Jabylgan,
// 			Biriktirildi: pr.Biriktirildi,
// 			KarauSan:     pr.KarauSan,
// 		})
// 	}

// 	fayl, err := os.Create("esep.json")
// 	if err != nil {
// 		fmt.Println("Файл жасау қатесі:", err)
// 		return
// 	}
// 	defer fayl.Close()

// 	encoder := json.NewEncoder(fayl)
// 	encoder.SetIndent("", "  ")
// 	if err := encoder.Encode(esep); err != nil {
// 		fmt.Println("JSON жазу қатесі:", err)
// 		return
// 	}

// 	fmt.Println("Есеп esep.json файлына жазылды")
// }
