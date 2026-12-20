package conditions

func ClassifyRequest(age int, hasID bool, balance float64, isVIP bool) string {
	//TODO: implement
	// Read README.md for the instructions
	if age <= 0 || balance < 0 {
		return "INVALID"
	} else if age < 18 || hasID == false {  //YOU CAN ALSO WRITE AS HASid:= false
		return "REJECTED"
	} else if isVIP == true && balance >= 10000 {
		return "VIP_ACCESS"
	} else if balance >= 1000 {
		return "STANDARD_ACCESS"
	} else {
		return "LIMITED_ACCESS"
	}
}

func EvaluateGrade(score int) string {
	//TODO: implement
	// Read README.md for the instructions
	switch {
	case score<0 || score >100 :
		return "INVALID"

	case score<=100 && score>=90 :
		return "A"
	
	case score<=89 && score>=80 :
		return "B"
	
	case score<=79 && score>=70 :
		return "C"

	case score<=69 && score>=60 :
		return "D"

	case score<=59 && score>=0 :
		return "F"
}
	return ""
}
