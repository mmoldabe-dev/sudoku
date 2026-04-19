package grid

import "fmt"

type Board [9][9]int


func Parse(args []string) (Board, error) {
	if len(args) != 9 {
		return Board{}, fmt.Errorf("need 9 rows, got %d", len(args))
	}

	var b Board
	for i, row := range args {
		runes := []rune(row)
		if len(runes) != 9 {
			return Board{}, fmt.Errorf("row %d: need 9 chars, got %d", i, len(runes))
		}
		for j, ch := range runes {
			switch {
			case ch == '.':
				b[i][j] = 0
			case ch >= '1' && ch <= '9':
				b[i][j] = int(ch - '0')
			default:
				return Board{}, fmt.Errorf("row %d: bad char %q", i, ch)
			}
		}
	}

	if !valid(b) {
		return Board{}, fmt.Errorf("board has conflicts")
	}

	return b, nil
}

func valid(b Board) bool {
	for i := 0; i < 9; i++ {
		row := map[int]bool{}
		col := map[int]bool{}
		for j := 0; j < 9; j++ {
			if v := b[i][j]; v != 0 {
				if row[v] {
					return false
				}
				row[v] = true
			}
			if v := b[j][i]; v != 0 {
				if col[v] {
					return false
				}
				col[v] = true
			}
		}
	}

	for br := 0; br < 3; br++ {
		for bc := 0; bc < 3; bc++ {
			box := map[int]bool{}
			for i := 0; i < 3; i++ {
				for j := 0; j < 3; j++ {
					if v := b[br*3+i][bc*3+j]; v != 0 {
						if box[v] {
							return false
						}
						box[v] = true
					}
				}
			}
		}
	}

	return true
}

func Print(b Board) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if j > 0 {
				fmt.Print(" ")
			}
			fmt.Print(b[i][j])
		}
		fmt.Println()
	}
}
