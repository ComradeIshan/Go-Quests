package functions
import ("errors"
 "strings")

// Divide returns a / b or an error if b == 0
func Divide(a, b int) (int, error) {
	// TODO: implement
	// Read README.md for instructions on returning proper errors
	if b == 0 {
		return 0, errors.New("Invalid")
	} else {
		result := a/b
		return result, nil
	}
	//return 0, nil
}

// SumAll returns the sum of all provided integers
func SumAll(nums ...int) int {
	// TODO: implement
	// Read README.md for instructions on handling variadic arguments
	total := 0
	for _, value := range nums {
		total += value

	}
	return total
}

// MaxMin returns the max and min of all provided integers
// Returns an error if no numbers are provided
func MaxMin(nums ...int) (int, int, error) {
	// TODO: implement
	// Read README.md for instructions on proper error handling
	if len(nums) == 0 {
		return 0, 0, errors.New("Wrong")
	}
		max := nums[0]
		min := nums[0]
		for _, value := range nums {
			if value > max{
				max = value
			} else if value < min{
				min = value
			}
		}
	return max, min, nil
}

// ConcatAll joins all strings using the provided separator
func ConcatAll(sep string, strs ...string) string {
	// TODO: implement
	// Read README.md for instructions on variadic strings
	return strings.Join(strs, sep)
}
