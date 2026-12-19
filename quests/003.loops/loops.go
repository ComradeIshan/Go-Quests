package loops

func SumEvenNumbers(n int) int {  //last integer tells that the function must return an integer
	sum := 0
	// TODO: implement
	// Read README.md for the instructions
	for i := 1; i <= n; i ++ {
		if i%2 == 0 {
			sum += i 
		}
	}
	return sum
}

func KeepOnlyConsonants(strs []string) []string {
	res := []string{}
	// TODO: implement
	// Read README.md for the instructions
	for _, word := range strs {
		temp := ""
		for _, ch := range word {
			if ch != 'a' && ch != 'e' && ch != 'i' && ch != 'o' && ch!= 'u' &&
			ch != 'A' && ch != 'E' && ch != 'I' && ch != 'O' && ch!= 'U'{
				temp += string(ch) //this converts the character into a string
			}
		}
		if temp != "" {
			res = append(res, temp)
		}
	}
	return res
}
