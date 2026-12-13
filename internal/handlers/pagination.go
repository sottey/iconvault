package handlers

func pageNumbers(page, totalPages int) []int {
	start, end := max(1, page-3), min(totalPages, page+3)
	var pages []int
	for i := start; i <= end; i++ {
		pages = append(pages, i)
	}
	return pages
}
