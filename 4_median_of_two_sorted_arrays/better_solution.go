func median(nums []int) float64 {
	n := len(nums)
	if n%2 == 0 {
		return float64(nums[n/2]+nums[n/2-1]) / 2
	}
	return float64(nums[n/2])
}

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	m := len(nums1)
	n := len(nums2)

	if m == 0 && n == 0 {
		return 0
	}
	if m == 0 {
		return median(nums2)
	}
	if n == 0 {
		return median(nums1)
	}

	if m > n {
		return findMedianSortedArrays(nums2, nums1)
	}

	partitionA := m / 2

	largest := max(nums1[m-1], nums2[n-1])
	smallest := min(nums1[0], nums2[0])

	for {
		partitionB := (m+n)/2 - partitionA

		maxLeftA := smallest
		if partitionA != 0 {
			maxLeftA = nums1[partitionA-1]
		}

		minRightA := largest
		if partitionA != m {
			minRightA = nums1[partitionA]
		}

		maxLeftB := smallest
		if partitionB != 0 {
			maxLeftB = nums2[partitionB-1]
		}

		minRightB := largest
		if partitionB != n {
			minRightB = nums2[partitionB]
		}

		if maxLeftA > minRightB {
			partitionA = partitionA - 1
			continue
		}

		if maxLeftB > minRightA {
			partitionA = partitionA + 1
			continue
		}

		if (m+n)%2 == 0 {
			return float64(max(maxLeftA, maxLeftB)+min(minRightA, minRightB)) / 2
		}
		return float64(min(minRightA, minRightB))
	}

	return 0
}
