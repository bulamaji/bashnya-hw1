package main

import "fmt"

func Biba(b int) string {
	var temp string
	switch b {
	case 1:
		temp = "один"
	case 2:
		temp = "два"
	case 3:
		temp = "три"
	case 4:
		temp = "четыре"
	case 5:
		temp = "пять"
	case 6:
		temp = "шесть"
	case 7:
		temp = "семь"
	case 8:
		temp = "восемь"
	case 9:
		temp = "девять"
	case 0:
		temp = ""
	}
	return temp
}
func Boba(c int) string {
	var temp1 string
	switch c {
	case 1:
		temp1 = "одиннадцать"
	case 2:
		temp1 = "двенадцать"
	case 3:
		temp1 = "тринадцать"
	case 4:
		temp1 = "четырнадцать"
	case 5:
		temp1 = "пятнадцать"
	case 6:
		temp1 = "шестнадцать"
	case 7:
		temp1 = "семнадцать"
	case 8:
		temp1 = "восемнадцать"
	case 9:
		temp1 = "девятнадцать"
	case 0:
		temp1 = "десять"
	}
	return temp1
}
func Tys(d int) string {
	var temp2 string
	switch d {
	case 1:
		temp2 = "одна тысяча"
	case 2:
		temp2 = "две тысячи"
	case 3:
		temp2 = "три тысячи"
	case 4:
		temp2 = "четыре тысячи"
	case 0:
		temp2 = ""
	default:
		temp2 = Biba(d) + " тысяч"
	}
	return temp2
}
func Tens(d int) string {
	var temp3 string
	switch d {
	case 2, 3:
		temp3 = Biba(d) + "дцать"
	case 4:
		temp3 = "сорок"
	case 9:
		temp3 = "девяносто"
	default:
		temp3 = Biba(d) + "десят"
	}
	return temp3
}

func Dich(a int) string {

	result := ""
	if a/100000 > 0 {
		result = "(слишком большой)"
		return result
	}
	tensThousand := (a / 10000) % 10
	if tensThousand == 1 && (a/1000)%10 != 0 {
		result += Boba((a / 1000) % 10)
	} else {
		result += Tens(tensThousand)
	}

	thousand := a / 1000
	result += Tys(thousand)

	remainder := a % 1000
	if remainder > 0 {
		if result != "" {
			result += " "
		}

		if remainder >= 100 {
			hundreds := remainder / 100
			switch hundreds {
			case 1:
				result += "сто"
			case 2:
				result += "двести"
			case 3, 4:
				result += Biba(hundreds) + "ста"
			default:
				result += Biba(hundreds) + "сот"
			}
			remainder %= 100
			if remainder > 0 {
				result += " "
			}
		}

		if remainder >= 20 {
			tens := remainder / 10
			result += Tens(tens)
			remainder %= 10
			if remainder > 0 {
				result += " " + Biba(remainder)
			}
		} else if remainder >= 10 {
			result += Boba(remainder - 10)
		} else if remainder > 0 {
			result += Biba(remainder)
		}
	}
	return result
}

func main() {
	var x int
	fmt.Scan(&x)
	if x >= 12307 {
		fmt.Println("Ту мач")
	} else {
		for x < 12307 {
			switch {
			case x < 0:
				x *= -1
			case x%7 == 0:
				x *= 39
			case x%9 == 0:
				x = x*13 + 1
				continue
			default:
				x = (x + 2) * 3
			}
			if x%13 == 0 && x%9 == 0 {
				fmt.Println("service error")
				return
			} else {
				x++
			}
		}
		fmt.Printf("Твой IQ: %d ", x)
		fmt.Printf("- %s\n", Dich(x))
	}
}
