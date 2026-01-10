func medianTimesTwo(nums []int) int {
	n := len(nums)
	if n%2 == 0 {
		return nums[n/2] + nums[n/2-1]
	}
	return nums[n/2] * 2
}

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	if len(nums1) == 0 && len(nums2) == 0 {
		return 0
	}
	if len(nums1) == 0 {
		return float64(medianTimesTwo(nums2)) / 2
	}
	if len(nums2) == 0 {
		return float64(medianTimesTwo(nums1)) / 2
	}

	m1 := medianTimesTwo(nums1)
	m2 := medianTimesTwo(nums2)
	if m1 == m2 {
		return float64(m1) / 2
	}

	var left []int
	var right []int
	if m1 < m2 {
		left = nums1
		right = nums2
	} else {
		left = nums2
		right = nums1
	}

	m := len(left)
	n := len(right)

	if m == 1 && n == 1 {
		return float64(left[0]+right[0]) / 2
	}

	if m == 1 {
		if len(right)%2 == 0 {
			return float64(max(left[0], right[n/2-1]))
		}
		return float64(max(left[0], right[n/2-1])+right[n/2]) / 2
	}

	if n == 1 {
		if len(left)%2 == 0 {
			return float64(min(right[0], left[m/2]))

		}
		return float64(min(right[0], left[m/2+1])+left[m/2]) / 2
	}

	if m == 2 && n == 2 {
		return float64(max(right[0], left[0])+min(right[1], left[1])) / 2
	}

	if m == 2 {
		if len(right)%2 == 0 {
			if left[0] < right[n/2-1] && left[1] < right[n/2-1] {
				return float64(max(left[1], right[n/2-2])+right[n/2-1]) / 2
			}
			if left[0] < right[n/2-1] && left[1] == right[n/2-1] {
				return float64(right[n/2-1])
			}
			if left[0] < right[n/2-1] && left[1] > right[n/2-1] {
				return float64(min(left[1], right[n/2])+right[n/2-1]) / 2
			}
			if left[0] == right[n/2-1] && left[1] == right[n/2-1] {
				return float64(right[n/2-1])
			}
			if left[0] == right[n/2-1] && left[1] > right[n/2-1] {
				return float64(right[n/2-1])
			}
			return float64(left[0]+left[1]) / 2
		}
		if left[0] < right[n/2] && left[1] < right[n/2] {
			return float64(max(right[n/2-1], left[1]))
		}
		return float64(right[n/2])
	}

	if n == 2 {
		if len(left)%2 == 0 {
			if right[0] > left[m/2] && right[1] > left[m/2] {
				return float64(left[m/2]+min(left[m/2+1], right[0])) / 2
			}
			if right[0] == left[m/2] && right[1] > left[m/2] {
				return float64(left[m/2])
			}
			if right[0] < left[m/2] && right[1] > left[m/2] {
				return float64(left[m/2]+max(left[m/2-1], right[0])) / 2
			}
			if right[0] == left[m/2] && right[1] == left[m/2] {
				return float64(left[m/2])
			}
			if right[0] < left[m/2] && right[1] == left[m/2] {
				return float64(left[m/2])
			}
			return float64(right[0]+right[1]) / 2
		}
		if right[0] > left[m/2] && right[1] > left[m/2] {
			return float64(min(left[m/2+1], right[0]))
		}
		return float64(left[m/2])
	}

	if m == 3 {
		if len(right)%2 == 0 {
			if left[0] < right[n/2-1] && left[1] < right[n/2-1] && left[2] < right[n/2-1] {
				return float64(max(right[n/2-2], left[2]))
			}
			if left[0] < right[n/2-1] && left[1] < right[n/2-1] && left[2] >= right[n/2-1] {
				return float64(max(right[n/2-2], right[n/2-1]))
			}
			if left[0] < right[n/2-1] && left[1] >= right[n/2-1] && left[2] >= right[n/2-1] {
				return float64(max(right[n/2-2], left[1]))
			}
			return float64(left[0])
		}
		if left[1] >= right[n/2] && left[2] >= right[n/2] {
			return float64(right[n/2]+min(right[n/2+1], left[1])) / 2
		}
		if left[2] >= right[n/2] {
			return float64(max(left[1], right[n/2-1])+right[n/2]) / 2
		}
		if len(right) > 4 {
			return float64(max(left[2], right[n/2-2])+max(right[n/2-1], left[1])) / 2
		}
		return float64(left[2]+max(right[n/2-1], left[1])) / 2
	}

	p := len(left[0 : m/2-1])  // all elements strictly lesser than the median
	q := len(right[n/2+1 : n]) // all elements strictly greater than the median
	r := min(p, q)
	// we can discard r elements from the search

	return findMedianSortedArrays(left[r:m], right[0:n-r])
}
