package analytics

type Sale struct {
	Product          string
	Category         string
	Quantity         int
	UnitPriceKopecks int64
	Cancelled        bool
}

type Report struct {
	RevenueKopecks    int64
	UnitsSold         int
	RevenueByCategory map[string]int64
	TopProduct        string
	InvalidSales      int
}

func AnalyzeSales(sales []Sale) Report {
	report := Report{
		RevenueByCategory: make(map[string]int64),
	}

	// Кол-во проданных единиц каждого товара
	productSales := make(map[string]int)

	for _, sale := range sales {

		if sale.Cancelled {
			continue
		}

		if sale.Product == "" ||
			sale.Category == "" ||
			sale.Quantity <= 0 ||
			sale.UnitPriceKopecks <= 0 {

			report.InvalidSales++
			continue
		}

		// Стоимость продажи
		revenue := int64(sale.Quantity) * sale.UnitPriceKopecks

		report.RevenueKopecks += revenue

		report.UnitsSold += sale.Quantity

		report.RevenueByCategory[sale.Category] += revenue

		productSales[sale.Product] += sale.Quantity
	}

	// Самый продаваемый товар
	for product, quantity := range productSales {
		if quantity > 0 &&
			(report.TopProduct == "" ||
				quantity > productSales[report.TopProduct] ||
				(quantity == productSales[report.TopProduct] &&
					product < report.TopProduct)) {

			report.TopProduct = product
		}
	}

	return report
}
