package main

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the database and creates tables if they don't exist
func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		return nil, err
	}

	// Enable foreign key support
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		return nil, err
	}

	// Create categories table
	statement, err := db.Prepare(`
		CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create products table
	statement, err = db.Prepare(`
        CREATE TABLE IF NOT EXISTS products (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL,
            description TEXT,
            price REAL NOT NULL,
            image_url TEXT,
			category_id INTEGER,
			FOREIGN KEY(category_id) REFERENCES categories(id)
        )
    `)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create reviews table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS reviews (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			rating INTEGER NOT NULL,
			comment TEXT,
			created_at DATETIME NOT NULL,
			FOREIGN KEY(product_id) REFERENCES products(id),
			FOREIGN KEY(user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create carts table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS carts (
			id INTEGER PRIMARY KEY AUTOINCREMENT
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create cart_items table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS cart_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cart_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL,
			FOREIGN KEY(cart_id) REFERENCES carts(id),
			FOREIGN KEY(product_id) REFERENCES products(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create users table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create orders table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL,
			FOREIGN KEY(user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create order_items table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			product_variant_id INTEGER,
			quantity INTEGER NOT NULL,
			price REAL NOT NULL,
			FOREIGN KEY(order_id) REFERENCES orders(id),
			FOREIGN KEY(product_id) REFERENCES products(id),
			FOREIGN KEY(product_variant_id) REFERENCES product_variants(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create product_variants table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS product_variants (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			sku TEXT UNIQUE,
			price REAL NOT NULL,
			stock INTEGER DEFAULT 0,
			attributes TEXT,
			image_url TEXT,
			is_active BOOLEAN DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(product_id) REFERENCES products(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create product_attributes table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS product_attributes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			required BOOLEAN DEFAULT 0,
			options TEXT
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create wishlist table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS wishlist (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id),
			FOREIGN KEY(product_id) REFERENCES products(id),
			UNIQUE(user_id, product_id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create user_profiles table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS user_profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL UNIQUE,
			first_name TEXT,
			last_name TEXT,
			email TEXT,
			phone TEXT,
			date_of_birth DATE,
			gender TEXT,
			avatar TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create user_addresses table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS user_addresses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			type TEXT NOT NULL,
			first_name TEXT NOT NULL,
			last_name TEXT NOT NULL,
			company TEXT,
			address1 TEXT NOT NULL,
			address2 TEXT,
			city TEXT NOT NULL,
			state TEXT NOT NULL,
			postal_code TEXT NOT NULL,
			country TEXT NOT NULL,
			phone TEXT,
			is_default BOOLEAN DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create user_preferences table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS user_preferences (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL UNIQUE,
			currency TEXT DEFAULT 'USD',
			language TEXT DEFAULT 'en',
			newsletter BOOLEAN DEFAULT 0,
			marketing_emails BOOLEAN DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create coupons table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS coupons (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			description TEXT,
			discount_type TEXT NOT NULL,
			discount_value REAL NOT NULL,
			minimum_amount REAL DEFAULT 0,
			maximum_discount REAL,
			usage_limit INTEGER,
			used_count INTEGER DEFAULT 0,
			valid_from DATETIME,
			valid_until DATETIME,
			is_active BOOLEAN DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create loyalty_points table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS loyalty_points (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			points INTEGER NOT NULL,
			description TEXT,
			order_id INTEGER,
			expires_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id),
			FOREIGN KEY(order_id) REFERENCES orders(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Create analytics_events table
	statement, err = db.Prepare(`
		CREATE TABLE IF NOT EXISTS analytics_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			event_type TEXT NOT NULL,
			user_id INTEGER,
			session_id TEXT,
			product_id INTEGER,
			order_id INTEGER,
			metadata TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id),
			FOREIGN KEY(product_id) REFERENCES products(id),
			FOREIGN KEY(order_id) REFERENCES orders(id)
		)
	`)
	if err != nil {
		return nil, err
	}
	statement.Exec()

	// Insert some sample data
	// In a real application, you would have a separate seeding process
	count := 0
	db.QueryRow("SELECT COUNT(*) FROM categories").Scan(&count)
	if count == 0 {
		db.Exec(`INSERT INTO categories (name) VALUES 
			('Electronics'), ('Books'), ('Clothing'), ('Home & Garden'), ('Sports'), ('Beauty'), ('Toys'), ('Automotive')`)
	}

	db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if count == 0 {
		db.Exec(`INSERT INTO products (name, description, price, image_url, category_id) VALUES
            ('MacBook Pro M3', 'The latest MacBook Pro with M3 chip, 16GB RAM, 512GB SSD. Perfect for professionals and creatives.', 2499.00, 'https://images.unsplash.com/photo-1517336714731-489689fd1ca8?w=400', 1),
            ('iPhone 15 Pro', 'The latest iPhone with A17 Pro chip, titanium design, and advanced camera system.', 1199.00, 'https://images.unsplash.com/photo-1592750475338-74b7b21085ab?w=400', 1),
            ('Samsung Galaxy S24 Ultra', 'Premium Android phone with S Pen, 200MP camera, and AI-powered features.', 1299.00, 'https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?w=400', 1),
            ('Sony WH-1000XM5', 'Industry-leading noise canceling wireless headphones with 30-hour battery life.', 399.00, 'https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=400', 1),
            ('iPad Air', 'Powerful tablet with M2 chip, 10.9-inch Liquid Retina display, and Apple Pencil support.', 599.00, 'https://images.unsplash.com/photo-1544244015-0df4b3ffc6b0?w=400', 1),
            ('Dell XPS 13', 'Ultra-portable laptop with 13.4-inch InfinityEdge display and 11th Gen Intel Core processor.', 1299.00, 'https://images.unsplash.com/photo-1496181133206-80ce9b88a853?w=400', 1),
            
            ('The Pragmatic Programmer', 'Your journey to mastery, 20th Anniversary Edition. Essential reading for software developers.', 49.99, 'https://images.unsplash.com/photo-1481627834876-b7833e8f5570?w=400', 2),
            ('Clean Code', 'A Handbook of Agile Software Craftsmanship by Robert C. Martin.', 39.99, 'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400', 2),
            ('Design Patterns', 'Elements of Reusable Object-Oriented Software by the Gang of Four.', 59.99, 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?w=400', 2),
            ('System Design Interview', 'An insider''s guide to system design interviews with real-world examples.', 34.99, 'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400', 2),
            
            ('Go Developer T-Shirt', 'Comfortable cotton t-shirt with Go programming language logo. Perfect for developers.', 24.99, 'https://images.unsplash.com/photo-1521572163474-6864f9cf17ab?w=400', 3),
            ('Fiber Framework Hoodie', 'Warm hoodie featuring the Fiber web framework logo. Great for coding sessions.', 49.99, 'https://images.unsplash.com/photo-1556821840-3a63f95609a7?w=400', 3),
            ('Tech Conference Polo', 'Professional polo shirt perfect for tech conferences and meetings.', 34.99, 'https://images.unsplash.com/photo-1594633312681-425c7b97ccd1?w=400', 3),
            ('Developer Jeans', 'Comfortable jeans designed for long coding sessions. Multiple pockets for gadgets.', 79.99, 'https://images.unsplash.com/photo-1542272604-787c3835535d?w=400', 3),
            
            ('Smart Home Hub', 'Control all your smart devices from one central hub with voice commands.', 199.00, 'https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400', 4),
            ('Robot Vacuum Cleaner', 'Intelligent robot vacuum with mapping technology and smartphone app control.', 299.00, 'https://images.unsplash.com/photo-1609205601515-1d56444b734c?w=400', 4),
            ('Smart LED Bulbs (4-pack)', 'WiFi-enabled LED bulbs with color changing and dimming capabilities.', 49.99, 'https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400', 4),
            ('Indoor Plant Kit', 'Complete kit for growing herbs indoors with LED grow lights.', 89.99, 'https://images.unsplash.com/photo-1416879595882-3373a0480b5b?w=400', 4),
            
            ('Yoga Mat Pro', 'Premium non-slip yoga mat with carrying strap. Perfect for home workouts.', 39.99, 'https://images.unsplash.com/photo-1544367567-0f2fcb009e0b?w=400', 5),
            ('Adjustable Dumbbells', 'Space-saving adjustable dumbbells with weight range from 5-50 lbs each.', 199.00, 'https://images.unsplash.com/photo-1571019613454-1cb2f99b2d8b?w=400', 5),
            ('Resistance Bands Set', 'Complete set of resistance bands for full-body workouts at home or gym.', 29.99, 'https://images.unsplash.com/photo-1571019613454-1cb2f99b2d8b?w=400', 5),
            ('Fitness Tracker', 'Advanced fitness tracker with heart rate monitoring and sleep tracking.', 149.00, 'https://images.unsplash.com/photo-1575311373937-040b8e1fd5b6?w=400', 5),
            
            ('Skincare Set', 'Complete skincare routine with cleanser, toner, and moisturizer.', 79.99, 'https://images.unsplash.com/photo-1556228720-195a672e8a03?w=400', 6),
            ('Hair Dryer Pro', 'Professional hair dryer with ionic technology and multiple heat settings.', 89.99, 'https://images.unsplash.com/photo-1522335789203-aabd1fc54bc9?w=400', 6),
            ('Makeup Brush Set', 'Professional makeup brush set with 12 brushes and carrying case.', 34.99, 'https://images.unsplash.com/photo-1556228720-195a672e8a03?w=400', 6),
            
            ('LEGO Creator Set', 'Build and rebuild three different models with this creative LEGO set.', 49.99, 'https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400', 7),
            ('Educational Robot Kit', 'Learn programming while building and coding your own robot.', 99.99, 'https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400', 7),
            ('Board Game Collection', 'Family-friendly board game collection with 6 classic games.', 39.99, 'https://images.unsplash.com/photo-1606092195730-5d7b9af1efc5?w=400', 7),
            
            ('Car Phone Mount', 'Magnetic car phone mount with wireless charging capability.', 29.99, 'https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400', 8),
            ('Dash Cam', 'HD dash cam with night vision and loop recording for vehicle security.', 89.99, 'https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400', 8),
            ('Car Air Freshener', 'Long-lasting car air freshener with natural essential oils.', 12.99, 'https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400', 8)
		`)
	}

	return db, nil
}