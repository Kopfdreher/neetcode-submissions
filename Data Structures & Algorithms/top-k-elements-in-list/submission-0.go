func topKFrequent(nums []int, k int) []int {
	count := [2001]int{}
	rtn := []int{}
	for i := 0; i < len(nums); i++ {
		count[nums[i] + 1000]++
	}
	for i := 0; i < k; i++ {
		largest := 0
		index := 0
		for j := 0; j < len(count); j++ {
			if count[j] > largest {
				largest = count[j]
				index = j
			}
		}
		rtn = append(rtn, index - 1000)
		count[index] = 0
	}
	return rtn
}