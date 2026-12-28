func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
    if len(nums2) < len(nums1) {
        nums1, nums2 = nums2, nums1
    }

    half := (len(nums1) + len(nums2) + 1) / 2
    l := 0
    r := len(nums1)

    for l <= r {
        i := l + (r-l)/2
        j := half - i

        aleft := math.MinInt64
        aright := math.MaxInt64
        bleft := math.MinInt64
        bright := math.MaxInt64

        if i > 0 {
            aleft = nums1[i-1]
        }
        if i < len(nums1) {
            aright = nums1[i]
        }
        if j > 0 {
            bleft = nums2[j-1]
        }
        if j < len(nums2) {
            bright = nums2[j]
        }

        if aleft <= bright && bleft <= aright {
            if (len(nums1)+len(nums2))%2 != 0 {
                return float64(max(aleft, bleft))
            }

            return (float64(max(aleft, bleft)) +
                float64(min(aright, bright))) / 2.0

        } else if aleft > bright {
            r = i - 1
        } else {
            l = i + 1
        }
    }

    return -1
}