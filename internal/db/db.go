package db

import (
	"database/sql"
	"fmt"
	"math/rand"
	"strconv"

	_ "modernc.org/sqlite"

	"github.com/its-Sohan/till/internal/models"
)

type DB struct {
	*sql.DB
}

func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	d := &DB{db}
	if err := d.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := d.seed(); err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}
	return d, nil
}

func (d *DB) migrate() error {
	d.Exec("CREATE TABLE IF NOT EXISTS schema_version (version INTEGER PRIMARY KEY)")

	var version int
	d.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&version)

	if version < 1 {
		if _, err := d.Exec(`
			CREATE TABLE IF NOT EXISTS products (
				code TEXT PRIMARY KEY,
				name TEXT NOT NULL,
				price INTEGER NOT NULL,
				tax_rate REAL NOT NULL DEFAULT 0.0
			);
			CREATE TABLE IF NOT EXISTS sales (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				subtotal INTEGER NOT NULL,
				tax INTEGER NOT NULL,
				total INTEGER NOT NULL,
				payment_method TEXT NOT NULL DEFAULT 'cash',
				amount_tendered INTEGER NOT NULL DEFAULT 0,
				change_given INTEGER NOT NULL DEFAULT 0,
				rounding_adjustment INTEGER NOT NULL DEFAULT 0,
				created_at TEXT NOT NULL DEFAULT (datetime('now'))
			);
			CREATE TABLE IF NOT EXISTS sale_items (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				sale_id INTEGER NOT NULL REFERENCES sales(id),
				product_code TEXT NOT NULL,
				product_name TEXT NOT NULL,
				quantity INTEGER NOT NULL,
				unit_price INTEGER NOT NULL,
				line_total INTEGER NOT NULL
			);
		`); err != nil {
			return err
		}
		d.Exec("INSERT INTO schema_version VALUES (1)")
		version = 1
	}

	if version < 2 {
		for _, col := range [][2]string{
			{"payment_method", "TEXT NOT NULL DEFAULT 'cash'"},
			{"amount_tendered", "INTEGER NOT NULL DEFAULT 0"},
			{"change_given", "INTEGER NOT NULL DEFAULT 0"},
			{"rounding_adjustment", "INTEGER NOT NULL DEFAULT 0"},
		} {
			d.Exec("ALTER TABLE sales ADD COLUMN " + col[0] + " " + col[1])
		}
		d.Exec("INSERT INTO schema_version VALUES (2)")
	}

	return nil
}

func (d *DB) seed() error {
	var count int
	err := d.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return d.seedFrom(generateProducts())
}

func (d *DB) seedFrom(products []models.Product) error {
	for _, p := range products {
		_, err := d.Exec(
			"INSERT INTO products (code, name, price, tax_rate) VALUES (?, ?, ?, ?)",
			p.Code, p.Name, p.Price, p.TaxRate,
		)
		if err != nil {
			return fmt.Errorf("seed product %s: %w", p.Code, err)
		}
	}
	return nil
}

func generateProducts() []models.Product {
	type variantDef struct {
		name     string
		variants []string
		minP     int64
		maxP     int64
		tax      float64
	}

	rng := rand.New(rand.NewSource(0))

	defs := []variantDef{
		{name: "Water", variants: []string{"250mL", "500mL", "1L", "2L"}, minP: 1000, maxP: 3500},
		{name: "Coke", variants: []string{"250mL", "500mL", "1L", "1.5L"}, minP: 2500, maxP: 8000, tax: 0.08},
		{name: "7Up", variants: []string{"250mL", "500mL", "1L", "1.5L"}, minP: 2500, maxP: 8000, tax: 0.08},
		{name: "Pepsi", variants: []string{"250mL", "500mL", "1L", "1.5L"}, minP: 2500, maxP: 8000, tax: 0.08},
		{name: "Fanta", variants: []string{"250mL", "500mL", "1L"}, minP: 2500, maxP: 7000, tax: 0.08},
		{name: "Sprite", variants: []string{"250mL", "500mL", "1L"}, minP: 2500, maxP: 7000, tax: 0.08},
		{name: "Mountain Dew", variants: []string{"250mL", "500mL"}, minP: 2500, maxP: 5000, tax: 0.08},
		{name: "Sting", variants: []string{"250mL", "500mL"}, minP: 2000, maxP: 3500, tax: 0.08},
		{name: "Mango Juice", variants: []string{"250mL", "500mL", "1L"}, minP: 2000, maxP: 5500, tax: 0.05},
		{name: "Orange Juice", variants: []string{"250mL", "500mL", "1L"}, minP: 2000, maxP: 5500, tax: 0.05},
		{name: "Lychee Juice", variants: []string{"250mL", "500mL"}, minP: 2000, maxP: 4500, tax: 0.05},
		{name: "Apple Juice", variants: []string{"250mL", "500mL"}, minP: 2000, maxP: 4500, tax: 0.05},
		{name: "Grape Juice", variants: []string{"250mL", "500mL"}, minP: 2000, maxP: 4500, tax: 0.05},
		{name: "Pran Mango Drink", variants: []string{"250mL", "500mL"}, minP: 1500, maxP: 2500, tax: 0.05},
		{name: "Speed Energy", variants: []string{"250mL", "500mL"}, minP: 3000, maxP: 6000, tax: 0.08},
		{name: "Red Bull", variants: []string{"250mL"}, minP: 3500, maxP: 5000, tax: 0.08},
		{name: "Pran Milk", variants: []string{"500mL", "1L"}, minP: 4000, maxP: 7000},
		{name: "Fresh Milk", variants: []string{"500mL", "1L"}, minP: 5000, maxP: 9000},
		{name: "UHT Milk", variants: []string{"500mL", "1L"}, minP: 5500, maxP: 10000},
		{name: "Nescafe", variants: []string{"50g", "100g", "200g"}, minP: 8000, maxP: 25000, tax: 0.05},
		{name: "Tea Ispahani", variants: []string{"25pk", "50pk", "100pk"}, minP: 3000, maxP: 12000, tax: 0.05},
		{name: "Tea Seylon", variants: []string{"25pk", "50pk", "100pk"}, minP: 2500, maxP: 10000, tax: 0.05},
		{name: "Pran Nimki", variants: []string{"200g", "400g"}, minP: 2000, maxP: 4000, tax: 0.08},
		{name: "Pran Chanachur", variants: []string{"100g", "200g", "400g"}, minP: 1500, maxP: 5000, tax: 0.08},
		{name: "Bombay Chanachur", variants: []string{"100g", "200g"}, minP: 1500, maxP: 3500, tax: 0.08},
		{name: "Lays Classic", variants: []string{"25g", "50g", "100g"}, minP: 1000, maxP: 3000, tax: 0.08},
		{name: "Lays Salted", variants: []string{"25g", "50g", "100g"}, minP: 1000, maxP: 3000, tax: 0.08},
		{name: "Lays Chili", variants: []string{"25g", "50g", "100g"}, minP: 1000, maxP: 3000, tax: 0.08},
		{name: "Kurkure", variants: []string{"35g", "70g", "140g"}, minP: 1000, maxP: 3500, tax: 0.08},
		{name: "Pringles Original", variants: []string{"110g", "165g"}, minP: 3500, maxP: 6000, tax: 0.08},
		{name: "Pringles Sour Cream", variants: []string{"110g", "165g"}, minP: 3500, maxP: 6000, tax: 0.08},
		{name: "Cheetos", variants: []string{"35g", "70g"}, minP: 1000, maxP: 2500, tax: 0.08},
		{name: "Pran Potato Cracker", variants: []string{"50g", "100g"}, minP: 1000, maxP: 2000, tax: 0.08},
		{name: "Marie Biscuit", variants: []string{"100g", "200g", "400g"}, minP: 1500, maxP: 5000, tax: 0.05},
		{name: "Glucose Biscuit", variants: []string{"100g", "200g", "400g"}, minP: 1000, maxP: 4500, tax: 0.05},
		{name: "Butter Biscuit", variants: []string{"100g", "200g", "400g"}, minP: 2000, maxP: 6000, tax: 0.05},
		{name: "Cream Biscuit Vanilla", variants: []string{"100g", "200g"}, minP: 1500, maxP: 3500, tax: 0.05},
		{name: "Cream Biscuit Choco", variants: []string{"100g", "200g"}, minP: 1500, maxP: 3500, tax: 0.05},
		{name: "Cream Biscuit Orange", variants: []string{"100g", "200g"}, minP: 1500, maxP: 3500, tax: 0.05},
		{name: "Digestive Biscuit", variants: []string{"100g", "200g"}, minP: 2500, maxP: 4500, tax: 0.05},
		{name: "Oreo", variants: []string{"72g", "150g", "300g"}, minP: 2000, maxP: 6000, tax: 0.08},
		{name: "Dairy Milk", variants: []string{"40g", "80g", "150g"}, minP: 2500, maxP: 8000, tax: 0.08},
		{name: "KitKat", variants: []string{"45g", "90g"}, minP: 2000, maxP: 4500, tax: 0.08},
		{name: "Snickers", variants: []string{"50g", "100g"}, minP: 2500, maxP: 5000, tax: 0.08},
		{name: "Mars", variants: []string{"50g", "100g"}, minP: 2500, maxP: 5000, tax: 0.08},
		{name: "Twix", variants: []string{"50g"}, minP: 2500, maxP: 3500, tax: 0.08},
		{name: "Bounty", variants: []string{"50g", "100g"}, minP: 2000, maxP: 4500, tax: 0.08},
		{name: "Lollipop", variants: []string{"1pk", "10pk"}, minP: 500, maxP: 2500, tax: 0.08},
		{name: "Bubble Gum", variants: []string{"1pk", "10pk", "50pk"}, minP: 200, maxP: 3000, tax: 0.08},
		{name: "Peanut Roasted", variants: []string{"100g", "200g"}, minP: 1500, maxP: 3500, tax: 0.05},
		{name: "Peanut Salted", variants: []string{"100g", "200g"}, minP: 1500, maxP: 3500, tax: 0.05},
		{name: "Cashew Nuts", variants: []string{"100g", "200g"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Almond", variants: []string{"100g", "200g"}, minP: 6000, maxP: 12000, tax: 0.05},
		{name: "Pistachio", variants: []string{"100g", "200g"}, minP: 8000, maxP: 15000, tax: 0.05},
		{name: "Sunflower Seeds", variants: []string{"100g", "200g"}, minP: 1500, maxP: 3000, tax: 0.05},
		{name: "Pumpkin Seeds", variants: []string{"100g", "200g"}, minP: 2000, maxP: 4000, tax: 0.05},
		{name: "Plain Cake", variants: []string{"100g", "200g", "400g"}, minP: 2000, maxP: 6000, tax: 0.05},
		{name: "Chocolate Cake", variants: []string{"100g", "200g", "400g"}, minP: 3000, maxP: 8000, tax: 0.05},
		{name: "Fruit Cake", variants: []string{"200g", "400g"}, minP: 3000, maxP: 7000, tax: 0.05},
		{name: "Sandwich Bread", variants: []string{"400g", "700g"}, minP: 3000, maxP: 5500},
		{name: "Brown Bread", variants: []string{"400g", "700g"}, minP: 3500, maxP: 6000},
		{name: "Bun", variants: []string{"1pk", "6pk"}, minP: 500, maxP: 3000, tax: 0.05},
		{name: "Paratha Frozen", variants: []string{"5pk", "10pk"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Miniket Rice", variants: []string{"1kg", "2kg", "5kg", "10kg"}, minP: 6500, maxP: 65000},
		{name: "Najirshail Rice", variants: []string{"1kg", "2kg", "5kg", "10kg"}, minP: 6000, maxP: 60000},
		{name: "Paijam Rice", variants: []string{"1kg", "2kg", "5kg"}, minP: 5500, maxP: 28000},
		{name: "Chinigura Rice", variants: []string{"1kg", "2kg"}, minP: 10000, maxP: 20000},
		{name: "Pran Fortified Rice", variants: []string{"1kg", "2kg", "5kg"}, minP: 7000, maxP: 34000},
		{name: "Basmati Rice", variants: []string{"1kg", "2kg"}, minP: 15000, maxP: 30000},
		{name: "Wheat Flour (Atta)", variants: []string{"1kg", "2kg", "5kg"}, minP: 3500, maxP: 17500},
		{name: "Maida Flour", variants: []string{"500g", "1kg", "2kg"}, minP: 2000, maxP: 8000},
		{name: "Soybean Oil", variants: []string{"500mL", "1L", "2L", "5L"}, minP: 8000, maxP: 80000},
		{name: "Palm Oil", variants: []string{"500mL", "1L", "2L", "5L"}, minP: 7000, maxP: 70000},
		{name: "Mustard Oil", variants: []string{"500mL", "1L", "2L"}, minP: 6000, maxP: 25000},
		{name: "Olive Oil", variants: []string{"250mL", "500mL", "1L"}, minP: 15000, maxP: 60000},
		{name: "Coconut Oil", variants: []string{"500mL", "1L"}, minP: 8000, maxP: 16000},
		{name: "Ghee", variants: []string{"200g", "500g", "1kg"}, minP: 12000, maxP: 60000, tax: 0.05},
		{name: "Mosur Dal (Red)", variants: []string{"500g", "1kg", "2kg"}, minP: 4000, maxP: 16000},
		{name: "Mug Dal", variants: []string{"500g", "1kg"}, minP: 5000, maxP: 10000},
		{name: "Boot Dal", variants: []string{"500g", "1kg"}, minP: 3000, maxP: 6000},
		{name: "Motor Dal (Pea)", variants: []string{"500g", "1kg"}, minP: 3500, maxP: 7000},
		{name: "Khesari Dal", variants: []string{"500g", "1kg"}, minP: 2500, maxP: 5000},
		{name: "Chickpeas (Chhola)", variants: []string{"500g", "1kg"}, minP: 4000, maxP: 8000},
		{name: "Soybean", variants: []string{"500g", "1kg"}, minP: 3000, maxP: 6000},
		{name: "Turmeric Pdr", variants: []string{"50g", "100g", "200g"}, minP: 1500, maxP: 5000},
		{name: "Chili Pdr", variants: []string{"50g", "100g", "200g"}, minP: 1500, maxP: 5000},
		{name: "Cumin Seed (Jeera)", variants: []string{"50g", "100g", "200g"}, minP: 2000, maxP: 6000},
		{name: "Coriander Pdr", variants: []string{"50g", "100g", "200g"}, minP: 1000, maxP: 3500},
		{name: "Garam Masala", variants: []string{"50g", "100g"}, minP: 2000, maxP: 4000},
		{name: "Bay Leaf", variants: []string{"10g", "25g"}, minP: 500, maxP: 1500},
		{name: "Cinnamon", variants: []string{"25g", "50g"}, minP: 1500, maxP: 3000},
		{name: "Cardamom", variants: []string{"10g", "25g"}, minP: 2000, maxP: 5000},
		{name: "Cloves", variants: []string{"10g", "25g"}, minP: 1500, maxP: 3500},
		{name: "Turmeric Root", variants: []string{"100g", "200g"}, minP: 1000, maxP: 2500},
		{name: "Ginger Fresh", variants: []string{"100g", "250g", "500g"}, minP: 1000, maxP: 3500},
		{name: "Garlic Fresh", variants: []string{"100g", "200g", "500g"}, minP: 1000, maxP: 4000},
		{name: "Salt (Molla)", variants: []string{"500g", "1kg", "2kg"}, minP: 1500, maxP: 4000},
		{name: "Sugar (Deshi)", variants: []string{"500g", "1kg", "2kg", "5kg"}, minP: 3500, maxP: 35000},
		{name: "Sugar (ACI)", variants: []string{"500g", "1kg", "2kg"}, minP: 3500, maxP: 14000},
		{name: "Cornflakes", variants: []string{"250g", "500g"}, minP: 4000, maxP: 8000, tax: 0.05},
		{name: "Oats", variants: []string{"250g", "500g", "1kg"}, minP: 3000, maxP: 12000, tax: 0.05},
		{name: "Semolina (Suji)", variants: []string{"500g", "1kg"}, minP: 2000, maxP: 5000},
		{name: "Vermicelli", variants: []string{"200g", "400g"}, minP: 2000, maxP: 4000},
		{name: "Maggi Noodles", variants: []string{"70g", "140g", "280g"}, minP: 1500, maxP: 5000, tax: 0.05},
		{name: "Mr. Noodles", variants: []string{"70g", "140g", "280g"}, minP: 1200, maxP: 4500, tax: 0.05},
		{name: "Polo Pasta", variants: []string{"200g", "400g"}, minP: 2000, maxP: 4000, tax: 0.05},
		{name: "Spaghetti", variants: []string{"200g", "400g"}, minP: 2500, maxP: 5000, tax: 0.05},
		{name: "Canned Tuna", variants: []string{"100g", "200g"}, minP: 3500, maxP: 7000, tax: 0.05},
		{name: "Canned Sardine", variants: []string{"125g", "250g"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Canned Beans", variants: []string{"200g", "400g"}, minP: 2500, maxP: 5000, tax: 0.05},
		{name: "Canned Tomato", variants: []string{"400g"}, minP: 3000, maxP: 4500, tax: 0.05},
		{name: "Canned Corn", variants: []string{"200g", "400g"}, minP: 2500, maxP: 4500, tax: 0.05},
		{name: "Tomato Ketchup", variants: []string{"300g", "500g", "1kg"}, minP: 3000, maxP: 9000, tax: 0.05},
		{name: "Chili Sauce", variants: []string{"300g", "500g"}, minP: 2500, maxP: 5000, tax: 0.05},
		{name: "Soy Sauce", variants: []string{"200mL", "500mL"}, minP: 2000, maxP: 5000, tax: 0.05},
		{name: "Mayonnaise", variants: []string{"200g", "500g"}, minP: 4000, maxP: 9000, tax: 0.05},
		{name: "Mustard Sauce", variants: []string{"200g", "500g"}, minP: 2000, maxP: 5000, tax: 0.05},
		{name: "Vinegar", variants: []string{"200mL", "500mL"}, minP: 1500, maxP: 3500},
		{name: "Cooking Soda", variants: []string{"100g", "200g"}, minP: 500, maxP: 1000},
		{name: "Baking Powder", variants: []string{"50g", "100g"}, minP: 500, maxP: 1500},
		{name: "Lux Soap", variants: []string{"75g", "125g"}, minP: 3500, maxP: 6000, tax: 0.05},
		{name: "Dove Soap", variants: []string{"75g", "125g"}, minP: 4500, maxP: 8000, tax: 0.05},
		{name: "Lifebuoy Soap", variants: []string{"75g", "125g"}, minP: 3000, maxP: 5500, tax: 0.05},
		{name: "Pears Soap", variants: []string{"75g", "125g"}, minP: 4000, maxP: 7000, tax: 0.05},
		{name: "Sandalina Soap", variants: []string{"75g", "125g"}, minP: 2500, maxP: 4000, tax: 0.05},
		{name: "Meri Soap", variants: []string{"50g", "75g"}, minP: 2000, maxP: 3500, tax: 0.05},
		{name: "Dove Body Wash", variants: []string{"200mL", "400mL"}, minP: 8000, maxP: 15000, tax: 0.05},
		{name: "Lifebuoy Body Wash", variants: []string{"200mL", "400mL"}, minP: 6000, maxP: 12000, tax: 0.05},
		{name: "Dettol Hand Wash", variants: []string{"200mL", "500mL"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Lifebuoy Hand Wash", variants: []string{"200mL", "500mL"}, minP: 3500, maxP: 8000, tax: 0.05},
		{name: "Shampoo Sunsilk", variants: []string{"50mL", "100mL", "200mL", "400mL"}, minP: 3000, maxP: 25000, tax: 0.05},
		{name: "Shampoo Clear", variants: []string{"50mL", "100mL", "200mL", "400mL"}, minP: 3500, maxP: 28000, tax: 0.05},
		{name: "Shampoo Pantene", variants: []string{"100mL", "200mL", "400mL"}, minP: 6000, maxP: 30000, tax: 0.05},
		{name: "Shampoo Dove", variants: []string{"100mL", "200mL", "400mL"}, minP: 6000, maxP: 30000, tax: 0.05},
		{name: "Shampoo Head&Shoulders", variants: []string{"100mL", "200mL", "400mL"}, minP: 6000, maxP: 30000, tax: 0.05},
		{name: "Conditioner Pantene", variants: []string{"100mL", "200mL"}, minP: 6000, maxP: 18000, tax: 0.05},
		{name: "Toothpaste Colgate", variants: []string{"50g", "100g", "150g"}, minP: 3000, maxP: 10000, tax: 0.05},
		{name: "Toothpaste Closeup", variants: []string{"50g", "100g", "150g"}, minP: 2500, maxP: 8000, tax: 0.05},
		{name: "Toothpaste Sensodyne", variants: []string{"50g", "100g"}, minP: 6000, maxP: 12000, tax: 0.05},
		{name: "Toothbrush Colgate", variants: []string{"soft", "medium", "hard"}, minP: 2500, maxP: 5000, tax: 0.05},
		{name: "Toothbrush Oral-B", variants: []string{"soft", "medium"}, minP: 4000, maxP: 8000, tax: 0.05},
		{name: "Listerine Mouthwash", variants: []string{"250mL", "500mL"}, minP: 8000, maxP: 15000, tax: 0.05},
		{name: "Dental Floss", variants: []string{"30m"}, minP: 3500, maxP: 5000, tax: 0.05},
		{name: "Detergent Rin", variants: []string{"100g", "200g", "500g", "1kg"}, minP: 1500, maxP: 12000, tax: 0.05},
		{name: "Detergent Surf Excel", variants: []string{"100g", "200g", "500g", "1kg"}, minP: 2000, maxP: 15000, tax: 0.05},
		{name: "Detergent Wheel", variants: []string{"100g", "200g", "500g"}, minP: 1000, maxP: 7000, tax: 0.05},
		{name: "Detergent Tibet", variants: []string{"100g", "200g", "500g"}, minP: 1000, maxP: 6000, tax: 0.05},
		{name: "Liquid Detergent", variants: []string{"500mL", "1L", "2L"}, minP: 4000, maxP: 15000, tax: 0.05},
		{name: "Fabric Softener", variants: []string{"500mL", "1L"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Harpic Bleach", variants: []string{"500mL", "1L"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Dishwash Liquid", variants: []string{"200mL", "500mL", "1L"}, minP: 2500, maxP: 8000, tax: 0.05},
		{name: "Dishwash Bar", variants: []string{"100g", "200g"}, minP: 1000, maxP: 3000, tax: 0.05},
		{name: "Floor Cleaner", variants: []string{"500mL", "1L"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Glass Cleaner", variants: []string{"500mL"}, minP: 3000, maxP: 5000, tax: 0.05},
		{name: "Harpic Toilet Cleaner", variants: []string{"500mL", "1L"}, minP: 4000, maxP: 8000, tax: 0.05},
		{name: "Mosquito Coil", variants: []string{"10pk", "20pk"}, minP: 2000, maxP: 4000, tax: 0.05},
		{name: "Mosquito Spray", variants: []string{"300mL", "600mL"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Tissue Box", variants: []string{"100pk", "200pk"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Toilet Tissue", variants: []string{"4pk", "12pk"}, minP: 4000, maxP: 12000, tax: 0.05},
		{name: "Paper Towel", variants: []string{"2pk", "6pk"}, minP: 4000, maxP: 12000, tax: 0.05},
		{name: "Party Napkin", variants: []string{"50pk", "100pk"}, minP: 2000, maxP: 4000, tax: 0.05},
		{name: "Wet Wipe", variants: []string{"30pk", "60pk"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Face Wash Clean&Clear", variants: []string{"50g", "100g"}, minP: 5000, maxP: 9000, tax: 0.05},
		{name: "Face Wash Pond's", variants: []string{"50g", "100g"}, minP: 5000, maxP: 9000, tax: 0.05},
		{name: "Face Wash Neutrogena", variants: []string{"50g", "100g"}, minP: 8000, maxP: 15000, tax: 0.05},
		{name: "Moisturizer Pond's", variants: []string{"50mL", "100mL"}, minP: 6000, maxP: 12000, tax: 0.05},
		{name: "Moisturizer Nivea", variants: []string{"50mL", "100mL", "200mL"}, minP: 6000, maxP: 18000, tax: 0.05},
		{name: "Deodorant Axe", variants: []string{"50mL", "100mL", "150mL"}, minP: 6000, maxP: 15000, tax: 0.05},
		{name: "Deodorant Nivea", variants: []string{"50mL", "100mL", "150mL"}, minP: 6000, maxP: 15000, tax: 0.05},
		{name: "Talc Powder", variants: []string{"100g", "200g"}, minP: 4000, maxP: 8000, tax: 0.05},
		{name: "Shaving Cream", variants: []string{"100g"}, minP: 4000, maxP: 7000, tax: 0.05},
		{name: "Gillette Razor", variants: []string{"2pk", "5pk"}, minP: 6000, maxP: 15000, tax: 0.05},
		{name: "Diaper Pampers", variants: []string{"S", "M", "L", "XL"}, minP: 15000, maxP: 35000, tax: 0.05},
		{name: "Diaper Molfix", variants: []string{"S", "M", "L", "XL"}, minP: 12000, maxP: 30000, tax: 0.05},
		{name: "Baby Wipes", variants: []string{"30pk", "60pk", "100pk"}, minP: 3500, maxP: 10000, tax: 0.05},
		{name: "Baby Oil", variants: []string{"100mL", "200mL"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Baby Shampoo", variants: []string{"100mL", "200mL"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Baby Lotion", variants: []string{"100mL", "200mL"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Baby Powder", variants: []string{"100g", "200g"}, minP: 3500, maxP: 7000, tax: 0.05},
		{name: "Baby Cereal", variants: []string{"200g", "400g"}, minP: 8000, maxP: 15000, tax: 0.05},
		{name: "Sanitary Pad Whisper", variants: []string{"8pk", "16pk", "24pk"}, minP: 5000, maxP: 15000, tax: 0.05},
		{name: "Sanitary Pad Stayfree", variants: []string{"8pk", "16pk", "24pk"}, minP: 4500, maxP: 14000, tax: 0.05},
		{name: "Sanitary Pad Kotex", variants: []string{"8pk", "16pk"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "Hair Remover", variants: []string{"1pk"}, minP: 5000, maxP: 8000, tax: 0.05},
		{name: "Notebook 80pg", variants: []string{"A4", "A5", "A6"}, minP: 4000, maxP: 8000, tax: 0.05},
		{name: "Notebook 200pg", variants: []string{"A4", "A5"}, minP: 7000, maxP: 12000, tax: 0.05},
		{name: "Pen Matador", variants: []string{"blue", "black"}, minP: 500, maxP: 1500, tax: 0.05},
		{name: "Pen Econo", variants: []string{"blue", "black", "red"}, minP: 1000, maxP: 2000, tax: 0.05},
		{name: "Pencil HB", variants: []string{"1pk", "5pk"}, minP: 500, maxP: 2500, tax: 0.05},
		{name: "Eraser", variants: []string{"small", "large"}, minP: 300, maxP: 1000, tax: 0.05},
		{name: "Sharpener", variants: []string{"1pk"}, minP: 500, maxP: 1000, tax: 0.05},
		{name: "Ruler", variants: []string{"6in", "12in"}, minP: 500, maxP: 1500, tax: 0.05},
		{name: "Permanent Marker", variants: []string{"black", "blue", "red"}, minP: 1500, maxP: 2500, tax: 0.05},
		{name: "Highlighter", variants: []string{"yellow", "green", "pink"}, minP: 2000, maxP: 3500, tax: 0.05},
		{name: "Glue Stick", variants: []string{"10g", "20g"}, minP: 1500, maxP: 2500, tax: 0.05},
		{name: "Cellophane Tape", variants: []string{"small", "large"}, minP: 1000, maxP: 2500, tax: 0.05},
		{name: "Match Box", variants: []string{"1pk", "10pk"}, minP: 500, maxP: 3000, tax: 0.05},
		{name: "Candle", variants: []string{"1pk", "10pk"}, minP: 500, maxP: 3000, tax: 0.05},
		{name: "Toothpick", variants: []string{"100pk"}, minP: 500, maxP: 1500, tax: 0.05},
		{name: "Straw", variants: []string{"50pk", "100pk"}, minP: 500, maxP: 2000, tax: 0.05},
		{name: "Garbage Bag", variants: []string{"10pk", "20pk"}, minP: 2000, maxP: 4000, tax: 0.05},
		{name: "Aluminum Foil", variants: []string{"5m", "10m"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Cling Wrap", variants: []string{"10m", "20m"}, minP: 2000, maxP: 4000, tax: 0.05},
		{name: "Zip Lock Bag", variants: []string{"10pk", "20pk"}, minP: 1500, maxP: 3000, tax: 0.05},
		{name: "Cooking Pan", variants: []string{"small", "medium", "large"}, minP: 15000, maxP: 45000, tax: 0.05},
		{name: "Plastic Plate", variants: []string{"10pk", "20pk"}, minP: 2000, maxP: 5000, tax: 0.05},
		{name: "Plastic Cup", variants: []string{"10pk", "20pk"}, minP: 1500, maxP: 3500, tax: 0.05},
		{name: "Steel Bowl", variants: []string{"small", "medium", "large"}, minP: 5000, maxP: 15000, tax: 0.05},
		{name: "Glass Set", variants: []string{"4pk", "6pk"}, minP: 8000, maxP: 15000, tax: 0.05},
		{name: "Steel Plate", variants: []string{"1pk"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Thermos Flask", variants: []string{"500mL", "1L"}, minP: 10000, maxP: 20000, tax: 0.05},
		{name: "Lunch Box", variants: []string{"small", "medium", "large"}, minP: 6000, maxP: 15000, tax: 0.05},
		{name: "Reusable Water Bottle", variants: []string{"500mL", "1L"}, minP: 5000, maxP: 12000, tax: 0.05},
		{name: "LED Bulb", variants: []string{"5W", "10W", "15W", "20W"}, minP: 3000, maxP: 10000, tax: 0.05},
		{name: "AA Battery", variants: []string{"2pk", "4pk", "8pk"}, minP: 2000, maxP: 8000, tax: 0.05},
		{name: "AAA Battery", variants: []string{"2pk", "4pk"}, minP: 2000, maxP: 6000, tax: 0.05},
		{name: "Extension Cord", variants: []string{"3m", "5m", "10m"}, minP: 8000, maxP: 20000, tax: 0.05},
		{name: "Power Bank", variants: []string{"5000mAh", "10000mAh", "20000mAh"}, minP: 20000, maxP: 60000, tax: 0.05},
		{name: "USB Cable", variants: []string{"1m", "2m"}, minP: 3000, maxP: 6000, tax: 0.05},
		{name: "Earbuds", variants: []string{"basic"}, minP: 5000, maxP: 10000, tax: 0.05},
		{name: "USB Mouse", variants: []string{"USB", "Wireless"}, minP: 8000, maxP: 20000, tax: 0.05},
		{name: "USB Keyboard", variants: []string{"basic"}, minP: 10000, maxP: 20000, tax: 0.05},
		{name: "Pillow", variants: []string{"cotton", "foam"}, minP: 10000, maxP: 25000, tax: 0.05},
		{name: "Blanket", variants: []string{"single", "double"}, minP: 15000, maxP: 40000, tax: 0.05},
		{name: "Face Towel", variants: []string{"face", "bath"}, minP: 5000, maxP: 15000, tax: 0.05},

		// extras to push past 500
		{name: "Mango (Fresh)", variants: []string{"1kg", "2kg"}, minP: 8000, maxP: 16000},
		{name: "Banana", variants: []string{"6pk", "12pk"}, minP: 3000, maxP: 6000},
		{name: "Apple (Fresh)", variants: []string{"1kg", "2kg"}, minP: 12000, maxP: 24000},
		{name: "Orange (Fresh)", variants: []string{"1kg", "2kg"}, minP: 10000, maxP: 20000},
		{name: "Potato", variants: []string{"1kg", "2kg", "5kg"}, minP: 3000, maxP: 15000},
		{name: "Onion", variants: []string{"1kg", "2kg", "5kg"}, minP: 4000, maxP: 20000},
		{name: "Tomato", variants: []string{"500g", "1kg"}, minP: 3000, maxP: 6000},
		{name: "Green Chili", variants: []string{"100g", "200g"}, minP: 1000, maxP: 2000},
		{name: "Cucumber", variants: []string{"1pk", "3pk"}, minP: 1500, maxP: 3000},
		{name: "Lemon", variants: []string{"4pk", "8pk"}, minP: 2000, maxP: 4000},
		{name: "Eggs (Farm)", variants: []string{"6pk", "12pk", "30pk"}, minP: 6000, maxP: 25000},
		{name: "Chicken (Broiler)", variants: []string{"500g", "1kg"}, minP: 8000, maxP: 16000, tax: 0.05},
		{name: "Beef (BD)", variants: []string{"500g", "1kg"}, minP: 30000, maxP: 60000, tax: 0.05},
		{name: "Mutton (BD)", variants: []string{"500g", "1kg"}, minP: 50000, maxP: 100000, tax: 0.05},
		{name: "Fish (Rui)", variants: []string{"500g", "1kg"}, minP: 12000, maxP: 24000, tax: 0.05},
		{name: "Fish (Pangas)", variants: []string{"500g", "1kg"}, minP: 7000, maxP: 14000, tax: 0.05},
		{name: "Prawn", variants: []string{"500g", "1kg"}, minP: 25000, maxP: 50000, tax: 0.05},
	}

	var products []models.Product
	code := 1000

	for _, def := range defs {
		for _, variant := range def.variants {
			price := def.minP + int64(rng.Intn(int(def.maxP-def.minP+1)))
			products = append(products, models.Product{
				Code:    strconv.Itoa(code),
				Name:    def.name + " " + variant,
				Price:   price,
				TaxRate: def.tax,
			})
			code++
			if code >= 1500 {
				goto done
			}
		}
	}

done:
	return products
}

func (d *DB) GetProduct(code string) (models.Product, error) {
	var p models.Product
	err := d.QueryRow(
		"SELECT code, name, price, tax_rate FROM products WHERE code = ?", code,
	).Scan(&p.Code, &p.Name, &p.Price, &p.TaxRate)
	if err != nil {
		return p, fmt.Errorf("product %s: %w", code, err)
	}
	return p, nil
}

type SaleParams struct {
	Items             []models.LineItem
	PaymentMethod     string
	AmountTendered    int64
	ChangeGiven       int64
	RoundingAdjustment int64
}

func (d *DB) CreateSale(p SaleParams) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var subtotal int64
	var tax int64
	for _, item := range p.Items {
		subtotal += item.LineTotal()
		tax += item.Tax()
	}
	total := subtotal + tax + p.RoundingAdjustment

	res, err := tx.Exec(
		`INSERT INTO sales (subtotal, tax, total, payment_method, amount_tendered, change_given, rounding_adjustment)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		subtotal, tax, total, p.PaymentMethod, p.AmountTendered, p.ChangeGiven, p.RoundingAdjustment,
	)
	if err != nil {
		return err
	}

	saleID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	for _, item := range p.Items {
		_, err := tx.Exec(
			`INSERT INTO sale_items (sale_id, product_code, product_name, quantity, unit_price, line_total)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			saleID, item.Product.Code, item.Product.Name, item.Quantity,
			item.Product.Price, item.LineTotal(),
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
