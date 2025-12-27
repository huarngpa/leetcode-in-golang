package p0001containerwithmostwater

func MaxArea(arr []int) int {
	var maxArea int
	for l, r := 0, len(arr)-1; l < r; {
		length := min(arr[l], arr[r])
		width := r - l
		area := length * width
		maxArea = max(area, maxArea)
		if arr[l] > arr[r] {
			r--
		} else {
			l++
		}
	}
	return maxArea
}
