package slice

func ProcessScores(scores []int) []int {
	//TODO: implement
	// Read README.md for the instructions
	res := []int{}
	for _, score := range scores {
		if score<0 || score>100 {
			continue
		} 
		if score<40 {
			score = 40	
		} 
		res = append(res, score) }
		if len(res) > 5 {
			for i, score := range res{
				res[i] = score + 5
			}
				for i, _ := range res{
					if res[i] > 100 {
					res[i] = 100
			}
	    }	
		}
			return res
				}
	

