package main

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
	"unicode"
)

const asc = `
⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⢻
⡄⠙⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠿⠿⣛⣛⣋⡉⠉⢉⣉⣛⣛⡛⠿⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠟⠁⣾
⣿⣄⠐⢨⡉⠉⠉⠉⠉⡉⠛⠻⠿⠿⢛⣭⣴⣾⣿⣿⣿⣿⣥⡐⣠⣽⣿⣿⣿⣿⣶⣦⣍⠛⠟⢋⣩⠍⠉⢉⠉⠀⢠⡖⢋⣼⣿
⣿⣿⣷⣄⣁⠀⠀⠓⠀⠁⢰⡆⠰⣶⣝⠻⠿⠿⣛⣫⣭⣵⣶⣶⣶⣶⣮⣭⣿⣛⠿⢟⣥⣶⠆⠘⠢⠀⠀⠈⣀⣀⣤⣶⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣷⠆⣠⣤⣀⠀⠛⢿⠇⣀⠻⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⣁⠸⡏⠉⠀⣠⣴⣶⣌⢻⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⡟⢡⣾⣿⣿⢟⡁⠀⠀⠐⣿⣷⡘⢿⣿⣿⣿⣿⣿⣿⣿⡿⢋⣾⡿⠀⠀⠐⡃⣬⡻⣿⡿⢧⠙⢿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⠏⠠⠠⠀⠿⣱⣿⣿⡌⣧⠀⠈⢿⡇⠀⠉⠛⠻⠿⠛⡛⠉⠀⢸⡿⠁⠀⣴⡿⢱⣿⣿⣎⠛⡀⣀⡈⢿⣿⣿⣿⣿
⣿⣿⣿⣿⠏⣴⣿⣧⠞⣼⣿⣿⣿⣷⡸⡆⠀⠀⢁⠀⠄⠩⣤⣶⣾⠟⣰⠀⢀⠀⠀⢰⣿⢃⣿⣿⣿⣿⣧⡹⣿⣿⡆⢻⣿⣿⣿
⣿⣿⣿⡏⣸⣿⣿⠏⣼⣿⣿⠿⠿⠿⠃⡀⠀⢰⢏⣴⣶⡄⣌⠛⣡⢠⣿⣷⡜⢧⠀⢀⣉⢘⣛⣻⠿⠿⣿⣷⡹⣿⣿⡌⣿⣿⣿
⣿⣿⣿⢠⣿⣿⡟⠘⠋⠵⠖⡫⠟⣡⡾⠁⢀⡆⠈⣴⣿⠇⢡⣶⡆⠘⢿⣯⡼⡞⡆⠀⠹⣷⣝⠫⠙⠓⠂⠉⠃⠻⣿⣷⠸⣿⣿
⣿⣿⡇⣼⣿⣧⢀⡀⠀⠀⠀⠤⠌⠉⠀⢠⠊⣇⠀⡟⢁⣚⡀⢛⠃⣉⣀⢉⡅⢠⠇⡆⠀⠀⠁⠐⡒⠂⠀⣀⣤⣰⣿⣿⡆⣿⣿
⣿⣿⡇⣿⣿⣿⢸⣿⣷⣦⣄⣀⠀⠀⠀⠸⠇⠘⠀⠙⢿⣿⠧⠈⣸⣿⣻⠟⠁⠀⠐⠣⠀⠀⢀⣀⣤⣶⣿⣿⣿⡇⣿⣿⡇⢹⣿
⣿⣿⡇⣿⣿⣿⢸⣿⣿⣿⣿⠿⣃⣴⡆⠀⠀⠀⢀⠀⠀⠘⢋⣤⣿⡋⠀⡀⢠⠀⠀⠀⠀⣿⣦⣍⡛⢿⣿⣿⣿⡇⢿⣿⡇⢸⣿
⣿⣿⡇⠿⠈⠁⠸⣿⠟⣋⣴⣾⣿⣿⠀⠀⢤⠀⢸⡄⢀⡠⣾⣿⣿⡇⣀⠃⢼⠀⠀⠀⢀⠸⠿⠿⠿⠶⠬⠙⠿⠇⠀⠀⠃⣾⣿
⣿⣿⣇⢰⣦⣾⡆⣴⣶⣶⣶⣶⣶⣦⡀⠀⠺⣿⡀⢀⣙⣿⣾⣿⡏⢼⣏⣅⠀⣰⡿⠂⠀⢠⣶⣶⣶⣿⣷⣾⡷⢸⣷⣸⠃⣿⣿
⣿⣿⣿⡌⣿⣿⣿⡘⣿⣿⣿⣿⣿⣿⣷⡀⠀⠈⠳⣘⢿⡍⣻⣿⣿⡋⣼⡟⡴⠋⠀⠀⣰⣿⣿⣿⣿⣿⣿⣿⢇⣿⣿⡟⣸⣿⣿
⣿⣿⣿⣷⡘⣿⣿⣷⡙⣿⣿⣿⣿⣿⣿⣷⣄⠀⠀⠘⣯⣇⢻⡟⣿⡇⣿⡟⠀⠠⢀⣴⣿⣿⣿⣿⣿⣿⣿⢏⣾⣿⡿⢠⣿⣿⣿
⣿⣿⣿⣿⣷⡘⣿⣿⣿⣜⢿⣿⣿⣿⣿⣿⣿⣷⣤⡀⢸⡏⣾⣇⣻⡇⣿⠁⣠⣶⣿⣿⣿⣿⣿⣿⣿⡿⣣⣾⣿⡿⢡⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣷⡘⢿⣿⣿⣦⡻⣿⣿⣿⣿⣿⣿⣿⡗⢈⠣⣿⣿⣿⣧⠹⡄⣿⣿⣿⣿⣿⣿⣿⣿⢋⣴⣿⣿⠟⣱⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣮⡻⣿⣿⣿⣮⣙⠿⣿⣿⣿⣿⣷⠈⠀⠙⠛⠛⠁⠀⡁⣿⣿⣿⣿⣿⠿⣋⣴⣿⣿⡿⢋⣼⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣷⣮⡻⢿⡇⠉⠀⢮⣽⣛⠿⢿⣎⠶⣄⠰⠆⣤⠞⣰⡿⠿⣛⣫⡅⢘⠹⣿⡿⢋⣴⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣶⣌⡂⢾⣿⣿⣿⣿⣷⣶⣦⠀⣀⡀⡀⣲⣶⣿⣿⣿⣿⣶⠄⢐⣤⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⣮⣍⣛⠿⠿⢿⣿⣷⠂⢠⠃⣿⠿⠿⠟⣛⣭⣴⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣶⣶⣶⡄⢰⣶⣶⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
`

func abstruct(x int, y string) string {
	uta := make([]rune, 0)
	randNum, _ := rand.Int(rand.Reader, big.NewInt(100125+1))
	strU := fmt.Sprintf("%s%d%s%s%d", y, x, y, y, randNum)
	for _, v := range strU {
		if unicode.IsDigit(v) {
			uta = append(uta, '+')
			uta = append(uta, '/')
			uta = append(uta, '0')
		} else {
			uta = append(uta, '-')
			uta = append(uta, '\\')
			uta = append(uta, '1')
		}
		uta = append(uta, '|')
		uta = append(uta, '>')
		uta = append(uta, '1')
		if int(v)%2 != 0 {
			uta = append(uta, '[')
			uta = append(uta, '<')
			uta = append(uta, '0')
		}
	}

	utaTubs := make([]rune, 0, len(uta))
	for _, v := range uta {
		randNum, _ := rand.Int(rand.Reader, big.NewInt(100))
		afus := int(randNum.Int64())
		utaTubs = append(utaTubs, v-1+2+rune(afus)-11)
		utaTubs = append(utaTubs, '>')
		if int(v)%2 != 1 {
			uta = append(uta, '<'+'<'+'>')
			uta = append(uta, '|')
			uta = append(uta, '1')
		}
	}

	utaAbs := make([]rune, 0, len(utaTubs))
	for i := len(utaTubs); i != 0; i-- {
		utaAbs = append(utaAbs, utaTubs[len(utaTubs)-i])
	}

	cups := sound(utaAbs)
	subUp := xorimori(cups)
	leftus := lebumu(subUp)
	return string(leftus)
}

func sound(runeSlice []rune) []rune {
	unx := make([]rune, 0)
	for _, v := range runeSlice {
		randNum, _ := rand.Int(rand.Reader, big.NewInt(100))
		afus := int(randNum.Int64())
		unx = append(unx, v+'/')
		unx = append(unx, '-'*rune(afus))
	}

	return unx
}

func xorimori(runeSlice []rune) []rune {
	unx := make([]rune, 0)
	for _, v := range runeSlice {
		randNum, _ := rand.Int(rand.Reader, big.NewInt(100))
		afus := int(randNum.Int64())
		unx = append(unx, '-'+'-'-rune(afus))
		unx = append(unx, v^rune(afus))
	}

	return unx
}

func lebumu(runeSlice []rune) []rune {
	unx := make([]rune, 0)
	for _, v := range runeSlice {
		randNum, _ := rand.Int(rand.Reader, big.NewInt(100))
		afus := int(randNum.Int64())
		unx = append(unx, '\\'+'-'-rune(afus)+'/')
		unx = append(unx, v>>rune(afus))
	}

	return unx
}

func safe(x string) string {
	b64 := base64.StdEncoding.EncodeToString([]byte(x))

	sha1Sum := sha1.Sum([]byte(b64))

	return hex.EncodeToString(sha1Sum[:])
}

func save(p, s string) {
	// _ = os.WriteFile(p, []byte(s), 0600)
	file, err := os.Create(p)
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()
	file.Write([]byte(s))
}

func main() {
	killGoat := flag.Bool("killsadgoat", false, "you want kill sad goat?")
	num := flag.Int("n", 0, "num")
	phase := flag.String("p", "", "phase")
	lo := flag.Int("l", 512, "length output")
	base64AndSha1 := flag.Bool("safe", false, "safe output, kill raw byte")
	path := flag.String("path", "", "path. /home/goat or c:\\goat")
	flag.Parse()
	if !*killGoat {
		os.Stdout.WriteString(fmt.Sprintf("\033[38;5;124m%s\033[0m\n", asc))
	}
	if *num == 0 || *phase == "" {
		fmt.Println("die")
		return
	}
	r := abstruct(*num, *phase)
	if *lo < 1 || *lo > len(r) {
		*lo = 512
	}
	t := r[:*lo]
	if *base64AndSha1 {
		t = safe(t)
	}
	os.Stdout.WriteString(t)
	if *path != "" {
		controlPath := filepath.Clean(*path)
		pathFull := filepath.Join(controlPath, fmt.Sprintf("goat++%s.bin", time.Now().Format("2006-01-02_15-04-05")))
		_ = os.MkdirAll(controlPath, 0600)
		save(pathFull, t)
	}
}
