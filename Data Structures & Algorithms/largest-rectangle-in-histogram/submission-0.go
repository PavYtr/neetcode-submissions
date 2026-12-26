func largestRectangleArea(heights []int) int {
    n := len(heights)

    lstack := make([]int, 0)
    rstack := make([]int, 0)

    left := make([]int, n)
    right := make([]int, n)

    for i := 0; i < n; i++ {
        for len(lstack) > 0 &&
            heights[lstack[len(lstack)-1]] >= heights[i] {
            lstack = lstack[:len(lstack)-1]
        }

        if len(lstack) == 0 {
            left[i] = -1
        } else {
            left[i] = lstack[len(lstack)-1]
        }

        lstack = append(lstack, i)
    }

    for i := n - 1; i >= 0; i-- {
        for len(rstack) > 0 &&
            heights[rstack[len(rstack)-1]] >= heights[i] {
            rstack = rstack[:len(rstack)-1]
        }

        if len(rstack) == 0 {
            right[i] = n
        } else {
            right[i] = rstack[len(rstack)-1]
        }

        rstack = append(rstack, i)
    }

    ans := 0

    for i, h := range heights {
        width := right[i] - left[i] - 1
        ans = max(ans, h * width)
    }

    return ans
}