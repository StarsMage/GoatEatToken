package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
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

func main() {
	fmt.Printf("\033[38;5;124m%s\033[0m\n", asc)
	var a int
	var b string
	fmt.Print("num phase ")
	fmt.Scan(&a, &b)
	fmt.Println(abstruct(a, b)[:512])
}
