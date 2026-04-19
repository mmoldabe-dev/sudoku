package grid


func Solve(b Board) (Board, bool) {
	var n int
	var sol Board
	fill(b, &n, &sol)
	return sol, n == 1
}

func fill(b Board, n *int, sol *Board) {
	if *n > 1 {
		return
	}

	r, c, ok := empty(b)
	if !ok {
		*n++
		*sol = b
		return
	}

	for d := 1; d <= 9; d++ {
		if fits(b, r, c, d) {
			b[r][c] = d
			fill(b, n, sol)
			b[r][c] = 0
		}
	}
}

func empty(b Board) (r, c int, ok bool) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if b[i][j] == 0 {
				return i, j, true
			}
		}
	}
	return 0, 0, false
}

func fits(b Board, r, c, d int) bool {
	for k := 0; k < 9; k++ {
		if b[r][k] == d || b[k][c] == d {
			return false
		}
	}

	sr, sc := (r/3)*3, (c/3)*3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if b[sr+i][sc+j] == d {
				return false
			}
		}
	}

	return true
}
