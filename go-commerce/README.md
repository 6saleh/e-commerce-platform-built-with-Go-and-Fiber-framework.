# Go-Commerce

A modern, high-performance e-commerce platform built with Go and Fiber framework.

## Features

### Core Features
- **Product Management**: Full CRUD operations for products with categories
- **Shopping Cart**: Persistent cart with session management
- **User Authentication**: Secure user registration and login
- **Order Management**: Complete order processing workflow
- **Review System**: Product reviews and ratings
- **Admin Panel**: Comprehensive admin dashboard

### Technical Features
- **High Performance**: Built with Go and Fiber for lightning-fast responses
- **Security**: CSRF protection, rate limiting, secure sessions
- **Modern UI**: Responsive design with Bootstrap 5
- **Clean Architecture**: Modular, maintainable code structure
- **Database**: SQLite3 with proper indexing and relationships
- **API**: RESTful API with proper error handling

## Quick Start

### Prerequisites
- Go 1.21 or higher
- Git

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd go-commerce
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

5. **Access the application**
   - Frontend: http://localhost:3000
   - Admin Panel: http://localhost:3000/admin
   - API: http://localhost:3000/api/v1

## Project Structure

```
go-commerce/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go           # Configuration management
│   ├── handlers/
│   │   ├── admin.go            # Admin panel handlers
│   │   ├── cart.go             # Cart management handlers
│   │   ├── order.go            # Order processing handlers
│   │   ├── product.go          # Product management handlers
│   │   └── user.go             # User authentication handlers
│   ├── middleware/
│   │   ├── auth.go             # Authentication middleware
│   │   └── error.go            # Error handling middleware
│   ├── models/
│   │   ├── cart.go             # Cart data models
│   │   ├── order.go            # Order data models
│   │   ├── product.go          # Product data models
│   │   └── user.go             # User data models
│   └── server/
│       └── server.go           # Server configuration
├── pkg/
│   └── database/
│       └── database.go         # Database connection and migrations
├── web/
│   ├── admin/
│   │   ├── index.html          # Admin panel HTML
│   │   └── admin.js            # Admin panel JavaScript
│   └── public/
│       ├── index.html          # Main store HTML
│       ├── app.js              # Frontend JavaScript
│       ├── style.css           # Custom CSS
│       └── favicon.ico         # Site favicon
├── .env                        # Environment variables
├── .env.example               # Environment variables template
├── go.mod                     # Go module file
├── go.sum                     # Go dependencies checksum
└── README.md                  # This file
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `3000` |
| `HOST` | Server host | `0.0.0.0` |
| `DATABASE_URL` | Database file path | `./database/store.db` |
| `JWT_SECRET` | JWT signing secret | `your-secret-key-change-this` |
| `SESSION_SECRET` | Session secret | `your-session-secret-change-this` |
| `RATE_LIMIT` | Requests per minute | `100` |

### Database

The application uses SQLite3 for simplicity and includes automatic migrations. The database file is created automatically on first run.

## API Endpoints

### Public Endpoints
- `GET /api/v1/products` - List products with pagination and filtering
- `GET /api/v1/products/:id` - Get product details
- `GET /api/v1/products/:id/reviews` - Get product reviews
- `GET /api/v1/categories` - List categories
- `POST /api/v1/register` - User registration
- `POST /api/v1/login` - User login
- `POST /api/v1/cart` - Create cart
- `GET /api/v1/cart/:id` - Get cart contents

### Protected Endpoints (Require Authentication)
- `POST /api/v1/products/:id/reviews` - Create product review
- `POST /api/v1/orders` - Create order
- `GET /api/v1/orders` - Get user orders

### Admin Endpoints (Require Admin Authentication)
- `GET /admin/dashboard` - Admin dashboard data
- `GET /admin/products` - List all products
- `POST /admin/products` - Create product
- `PUT /admin/products/:id` - Update product
- `DELETE /admin/products/:id` - Delete product
- `GET /admin/orders` - List all orders
- `PUT /admin/orders/:id` - Update order status
- `GET /admin/users` - List all users

## Development

### Running in Development Mode

1. **Start the server**
   ```bash
   go run cmd/server/main.go
   ```

2. **Enable hot reload (optional)**
   ```bash
   go install github.com/cosmtrek/air@latest
   air
   ```

### Building for Production

1. **Build the binary**
   ```bash
   go build -o go-commerce cmd/server/main.go
   ```

2. **Run the binary**
   ```bash
   ./go-commerce
   ```

## Deployment

### Docker Deployment

1. **Create Dockerfile**
   ```dockerfile
   FROM golang:1.21-alpine AS builder
   WORKDIR /app
   COPY . .
   RUN go mod download
   RUN go build -o go-commerce cmd/server/main.go

   FROM alpine:latest
   RUN apk --no-cache add ca-certificates
   WORKDIR /root/
   COPY --from=builder /app/go-commerce .
   COPY --from=builder /app/web ./web
   EXPOSE 3000
   CMD ["./go-commerce"]
   ```

2. **Build and run**
   ```bash
   docker build -t go-commerce .
   docker run -p 3000:3000 go-commerce
   ```

### Environment Setup

For production deployment, ensure you:

1. **Set secure secrets** in your environment variables
2. **Use a production database** (PostgreSQL recommended)
3. **Enable HTTPS** with proper SSL certificates
4. **Set up monitoring** and logging
5. **Configure backup** strategies

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Roadmap

### Phase 1: Core Features ✅
- [x] Product management
- [x] Shopping cart
- [x] User authentication
- [x] Order processing
- [x] Admin panel
- [x] Review system

### Phase 2: Enhanced Features 🚧
- [ ] Payment integration (Stripe)
- [ ] Email notifications
- [ ] Inventory management
- [ ] Advanced search
- [ ] Product variants
- [ ] Coupon system

### Phase 3: Advanced Features 📋
- [ ] Multi-tenancy (SaaS)
- [ ] Analytics dashboard
- [ ] Mobile app
- [ ] API rate limiting
- [ ] Caching layer
- [ ] Microservices architecture

## Support

For support, email support@go-commerce.com or create an issue in the repository.

## Acknowledgments

- [Fiber](https://gofiber.io/) - Web framework
- [Bootstrap](https://getbootstrap.com/) - CSS framework
- [SQLite](https://www.sqlite.org/) - Database engine