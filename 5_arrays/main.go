package main

// NOTE: An array's length/size is encoded in it's type
// e.g., [5]int != [2]int

func SumArr(numbers [5]int) int {
	sum := 0
	for _, v := range numbers {
		sum += v
	}
	return sum
}

func SumSlice(numbers []int) int {
	sum := 0
	for _, v := range numbers {
		sum += v
	}
	return sum
}

func SumAll(numbersToSum ...[]int) []int {
	lengthOfNumbers := len(numbersToSum)
	sums := make([]int, lengthOfNumbers)

	for i, numbers := range numbersToSum {
		sums[i] = SumSlice(numbers)
	}

	return sums
}

func SumAllTails(numbersToSum ...[]int) []int {
	var sums []int
	for _, numbers := range numbersToSum {
		if len(numbers) == 0 {
			sums = append(sums, 0)
		} else {
			tail := numbers[1:]
			sums = append(sums, SumSlice(tail))
		}
	}
	return sums
}

func Clone(src []int) []int {
	arrCopy := make([]int, len(src))

	for i, v := range src {
		arrCopy[i] = v
	}

	return arrCopy
}
