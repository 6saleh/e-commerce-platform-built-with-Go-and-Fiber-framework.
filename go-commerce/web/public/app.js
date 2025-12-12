// Go-Commerce Frontend Application
class GoCommerceApp {
    constructor() {
        this.cartId = localStorage.getItem('cartId');
        this.loggedIn = false;
        this.userId = null;
        this.currentPage = 1;
        this.currentLimit = 12;
        this.currentSearch = '';
        this.currentCategory = '';
        this.currentSort = 'newest';
        
        this.init();
    }

    init() {
        this.setupEventListeners();
        this.checkLoginStatus();
        this.fetchProducts();
        this.fetchCategories();
        this.updateCartCount();
    }

    setupEventListeners() {
        // Search and filter
        document.getElementById('search-bar').addEventListener('input', 
            this.debounce((e) => this.handleSearch(e.target.value), 300));
        document.getElementById('category-filter').addEventListener('change', 
            (e) => this.handleCategoryFilter(e.target.value));

        // Sorting
        document.getElementById('sort-price-low').addEventListener('click', 
            () => this.handleSort('price-low'));
        document.getElementById('sort-price-high').addEventListener('click', 
            () => this.handleSort('price-high'));

        // Cart
        document.getElementById('cart-button').addEventListener('click', 
            () => this.showCart());
        document.getElementById('checkout-button').addEventListener('click', 
            () => this.handleCheckout());

        // Auth
        document.getElementById('login-button').addEventListener('click', 
            () => this.handleLoginClick());
        document.getElementById('orders-button').addEventListener('click', 
            () => this.showOrders());

        // Forms
        document.getElementById('login-form').addEventListener('submit', 
            (e) => this.handleLogin(e));
        document.getElementById('register-form').addEventListener('submit', 
            (e) => this.handleRegister(e));

        // Form switching
        document.getElementById('show-register').addEventListener('click', 
            (e) => this.showRegisterForm(e));
        document.getElementById('show-login').addEventListener('click', 
            (e) => this.showLoginForm(e));

        // Product list event delegation
        document.getElementById('product-list').addEventListener('click', 
            (e) => this.handleProductListClick(e));

        // Smooth scrolling for anchor links
        document.querySelectorAll('a[href^="#"]').forEach(anchor => {
            anchor.addEventListener('click', (e) => {
                e.preventDefault();
                const target = document.querySelector(anchor.getAttribute('href'));
                if (target) {
                    target.scrollIntoView({ behavior: 'smooth' });
                }
            });
        });
    }

    // API Methods
    async apiCall(endpoint, options = {}) {
        const defaultOptions = {
            headers: {
                'Content-Type': 'application/json',
            },
        };

        const config = { ...defaultOptions, ...options };
        
        try {
            const response = await fetch(`/api/v1${endpoint}`, config);
            
            if (!response.ok) {
                const error = await response.json();
                throw new Error(error.error || 'Request failed');
            }
            
            return await response.json();
        } catch (error) {
            console.error('API Error:', error);
            this.showNotification(error.message, 'error');
            throw error;
        }
    }

    // Authentication
    async checkLoginStatus() {
        try {
            const data = await this.apiCall('/me');
            this.loggedIn = data.loggedIn;
            if (this.loggedIn) {
                this.userId = data.user.userID;
                this.updateLoginButton();
            }
        } catch (error) {
            this.loggedIn = false;
            this.userId = null;
        }
    }

    async handleLogin(event) {
        event.preventDefault();
        
        const username = document.getElementById('login-username').value;
        const password = document.getElementById('login-password').value;

        if (!username || !password) {
            this.showNotification('Please fill in all fields', 'error');
            return;
        }

        try {
            await this.apiCall('/login', {
                method: 'POST',
                body: JSON.stringify({ username, password }),
            });

            this.showNotification('Login successful!', 'success');
            this.checkLoginStatus();
            this.hideModal('login-modal');
            this.clearForm('login-form');
        } catch (error) {
            this.showNotification('Login failed. Please check your credentials.', 'error');
        }
    }

    async handleRegister(event) {
        event.preventDefault();
        
        const username = document.getElementById('register-username').value;
        const email = document.getElementById('register-email').value;
        const firstName = document.getElementById('register-firstname').value;
        const lastName = document.getElementById('register-lastname').value;
        const password = document.getElementById('register-password').value;

        if (!username || !email || !firstName || !lastName || !password) {
            this.showNotification('Please fill in all fields', 'error');
            return;
        }

        if (password.length < 6) {
            this.showNotification('Password must be at least 6 characters', 'error');
            return;
        }

        try {
            await this.apiCall('/register', {
                method: 'POST',
                body: JSON.stringify({ username, email, firstName, lastName, password }),
            });

            this.showNotification('Registration successful! Please log in.', 'success');
            this.showLoginForm();
            this.clearForm('register-form');
        } catch (error) {
            this.showNotification('Registration failed. Please try again.', 'error');
        }
    }

    async handleLogout() {
        try {
            await this.apiCall('/logout', { method: 'POST' });
            this.loggedIn = false;
            this.userId = null;
            this.updateLoginButton();
            this.showNotification('Logged out successfully', 'success');
        } catch (error) {
            this.showNotification('Logout failed', 'error');
        }
    }

    // Product Management
    async fetchProducts(page = 1, limit = 12, search = '', category = '') {
        this.showLoading(true);
        
        try {
            const params = new URLSearchParams({
                page: page.toString(),
                limit: limit.toString(),
                ...(search && { search }),
                ...(category && { category }),
            });

            const data = await this.apiCall(`/products?${params}`);
            
            this.renderProducts(data.products);
            this.renderPagination(data.pagination);
            this.updateProductCount(data.pagination.total);
            
            this.currentPage = page;
            this.currentLimit = limit;
            this.currentSearch = search;
            this.currentCategory = category;
        } catch (error) {
            this.showNoProducts();
        } finally {
            this.showLoading(false);
        }
    }

    async fetchCategories() {
        try {
            const categories = await this.apiCall('/categories');
            this.renderCategories(categories);
        } catch (error) {
            console.error('Failed to fetch categories:', error);
        }
    }

    async getProductDetails(productId) {
        try {
            const product = await this.apiCall(`/products/${productId}`);
            const reviews = await this.apiCall(`/products/${productId}/reviews`);
            return { product, reviews };
        } catch (error) {
            throw error;
        }
    }

    // Cart Management
    async getOrCreateCart() {
        if (this.cartId) {
            return this.cartId;
        }
        
        try {
            const data = await this.apiCall('/cart', { method: 'POST' });
            this.cartId = data.id;
            localStorage.setItem('cartId', this.cartId);
            return this.cartId;
        } catch (error) {
            throw error;
        }
    }

    async addToCart(productId, quantity = 1) {
        try {
            const cartId = await this.getOrCreateCart();
            await this.apiCall(`/cart/${cartId}/items`, {
                method: 'POST',
                body: JSON.stringify({ productId, quantity }),
            });
            
            this.showNotification('Product added to cart!', 'success');
            this.updateCartCount();
        } catch (error) {
            this.showNotification('Failed to add product to cart', 'error');
        }
    }

    async updateCartCount() {
        try {
            const cartId = await this.getOrCreateCart();
            const cart = await this.apiCall(`/cart/${cartId}`);
            const count = cart.items ? cart.items.length : 0;
            document.getElementById('cart-count').textContent = count;
        } catch (error) {
            document.getElementById('cart-count').textContent = '0';
        }
    }

    async showCart() {
        try {
            const cartId = await this.getOrCreateCart();
            const cart = await this.apiCall(`/cart/${cartId}`);
            this.renderCart(cart);
            this.showModal('cart-modal');
        } catch (error) {
            this.showNotification('Failed to load cart', 'error');
        }
    }

    async handleCheckout() {
        if (!this.loggedIn) {
            this.showNotification('Please log in to checkout', 'error');
            this.showModal('login-modal');
            return;
        }

        // For now, just show a message
        this.showNotification('Checkout functionality coming soon!', 'info');
    }

    // Order Management
    async showOrders() {
        if (!this.loggedIn) {
            this.showNotification('Please log in to view orders', 'error');
            this.showModal('login-modal');
            return;
        }

        try {
            const orders = await this.apiCall('/orders');
            this.renderOrders(orders);
            this.showModal('orders-modal');
        } catch (error) {
            this.showNotification('Failed to load orders', 'error');
        }
    }

    // UI Rendering
    renderProducts(products) {
        const container = document.getElementById('product-list');
        
        if (!products || products.length === 0) {
            this.showNoProducts();
            return;
        }

        container.innerHTML = products.map(product => `
            <div class="col-md-4 col-lg-3 mb-4">
                <div class="card product-card h-100" data-product-id="${product.id}">
                    <div class="position-relative">
                        <img src="${product.imageUrl || 'https://via.placeholder.com/300x200?text=No+Image'}" 
                             class="card-img-top" alt="${product.name}"
                             loading="lazy">
                        <span class="stock-badge ${this.getStockClass(product.stockQuantity)}">
                            ${this.getStockText(product.stockQuantity)}
                        </span>
                    </div>
                    <div class="card-body d-flex flex-column">
                        <h5 class="card-title">${product.name}</h5>
                        <p class="card-text text-muted small">${product.description || 'No description available'}</p>
                        <div class="mt-auto">
                            <div class="price mb-3">$${product.price.toFixed(2)}</div>
                            <button class="btn btn-primary w-100 add-to-cart-btn" 
                                    data-product-id="${product.id}"
                                    ${product.stockQuantity <= 0 ? 'disabled' : ''}>
                                <i class="bi bi-cart-plus me-1"></i>
                                ${product.stockQuantity <= 0 ? 'Out of Stock' : 'Add to Cart'}
                            </button>
                        </div>
                    </div>
                </div>
            </div>
        `).join('');

        // Add fade-in animation
        container.classList.add('fade-in');
    }

    renderCategories(categories) {
        const select = document.getElementById('category-filter');
        select.innerHTML = '<option value="">All Categories</option>' +
            categories.map(category => 
                `<option value="${category.id}">${category.name}</option>`
            ).join('');
    }

    renderPagination(pagination) {
        const container = document.getElementById('pagination');
        
        if (pagination.totalPages <= 1) {
            container.innerHTML = '';
            return;
        }

        let html = '';
        
        // Previous button
        html += `
            <li class="page-item ${pagination.page === 1 ? 'disabled' : ''}">
                <a class="page-link" href="#" data-page="${pagination.page - 1}">Previous</a>
            </li>
        `;

        // Page numbers
        const startPage = Math.max(1, pagination.page - 2);
        const endPage = Math.min(pagination.totalPages, pagination.page + 2);

        for (let i = startPage; i <= endPage; i++) {
            html += `
                <li class="page-item ${i === pagination.page ? 'active' : ''}">
                    <a class="page-link" href="#" data-page="${i}">${i}</a>
                </li>
            `;
        }

        // Next button
        html += `
            <li class="page-item ${pagination.page === pagination.totalPages ? 'disabled' : ''}">
                <a class="page-link" href="#" data-page="${pagination.page + 1}">Next</a>
            </li>
        `;

        container.innerHTML = html;

        // Add event listeners
        container.addEventListener('click', (e) => {
            e.preventDefault();
            if (e.target.classList.contains('page-link')) {
                const page = parseInt(e.target.dataset.page);
                if (page >= 1 && page <= pagination.totalPages) {
                    this.fetchProducts(page, this.currentLimit, this.currentSearch, this.currentCategory);
                }
            }
        });
    }

    renderCart(cart) {
        const container = document.getElementById('cart-items');
        
        if (!cart.items || cart.items.length === 0) {
            container.innerHTML = `
                <div class="text-center py-4">
                    <i class="bi bi-cart-x display-1 text-muted"></i>
                    <h5 class="mt-3">Your cart is empty</h5>
                    <p class="text-muted">Add some products to get started!</p>
                </div>
            `;
            document.getElementById('cart-total').textContent = '0.00';
            return;
        }

        let total = 0;
        container.innerHTML = cart.items.map(item => {
            const itemTotal = item.product.price * item.quantity;
            total += itemTotal;
            
            return `
                <div class="cart-item d-flex align-items-center">
                    <img src="${item.product.imageUrl || 'https://via.placeholder.com/60x60?text=No+Image'}" 
                         class="cart-item-image me-3" alt="${item.product.name}">
                    <div class="cart-item-details flex-grow-1">
                        <div class="cart-item-name">${item.product.name}</div>
                        <div class="cart-item-price">$${item.product.price.toFixed(2)} each</div>
                    </div>
                    <div class="cart-item-quantity me-3">
                        <button class="quantity-btn" onclick="app.updateCartItemQuantity(${item.id}, ${item.quantity - 1})">-</button>
                        <span class="mx-2">${item.quantity}</span>
                        <button class="quantity-btn" onclick="app.updateCartItemQuantity(${item.id}, ${item.quantity + 1})">+</button>
                    </div>
                    <div class="cart-item-total fw-bold">
                        $${itemTotal.toFixed(2)}
                    </div>
                </div>
            `;
        }).join('');

        document.getElementById('cart-total').textContent = total.toFixed(2);
    }

    renderOrders(orders) {
        const container = document.getElementById('order-list');
        
        if (!orders || orders.length === 0) {
            container.innerHTML = `
                <div class="text-center py-4">
                    <i class="bi bi-box-seam display-1 text-muted"></i>
                    <h5 class="mt-3">No orders yet</h5>
                    <p class="text-muted">Your order history will appear here.</p>
                </div>
            `;
            return;
        }

        container.innerHTML = orders.map(order => `
            <div class="order-item">
                <div class="order-header d-flex justify-content-between align-items-center">
                    <div>
                        <h6 class="mb-1">Order #${order.id}</h6>
                        <small class="text-muted">${new Date(order.createdAt).toLocaleDateString()}</small>
                    </div>
                    <div class="text-end">
                        <div class="order-status ${order.status}">${order.status}</div>
                        <div class="fw-bold mt-1">$${order.totalAmount.toFixed(2)}</div>
                    </div>
                </div>
                <div class="p-3">
                    <div class="row">
                        ${order.items.map(item => `
                            <div class="col-md-6 mb-2">
                                <div class="d-flex align-items-center">
                                    <img src="${item.product.imageUrl || 'https://via.placeholder.com/40x40?text=No+Image'}" 
                                         class="me-2" width="40" height="40" alt="${item.product.name}">
                                    <div>
                                        <div class="fw-bold small">${item.product.name}</div>
                                        <div class="text-muted small">${item.quantity} x $${item.price.toFixed(2)}</div>
                                    </div>
                                </div>
                            </div>
                        `).join('')}
                    </div>
                </div>
            </div>
        `).join('');
    }

    // Event Handlers
    handleSearch(searchTerm) {
        this.currentSearch = searchTerm;
        this.fetchProducts(1, this.currentLimit, searchTerm, this.currentCategory);
    }

    handleCategoryFilter(categoryId) {
        this.currentCategory = categoryId;
        this.fetchProducts(1, this.currentLimit, this.currentSearch, categoryId);
    }

    handleSort(sortType) {
        this.currentSort = sortType;
        // Implement sorting logic here
        this.fetchProducts(this.currentPage, this.currentLimit, this.currentSearch, this.currentCategory);
    }

    handleProductListClick(event) {
        const addToCartBtn = event.target.closest('.add-to-cart-btn');
        const productCard = event.target.closest('.product-card');
        
        if (addToCartBtn) {
            const productId = parseInt(addToCartBtn.dataset.productId);
            this.addToCart(productId);
        } else if (productCard) {
            const productId = parseInt(productCard.dataset.productId);
            this.showProductDetails(productId);
        }
    }

    async showProductDetails(productId) {
        try {
            const { product, reviews } = await this.getProductDetails(productId);
            this.renderProductModal(product, reviews);
            this.showModal('product-modal');
        } catch (error) {
            this.showNotification('Failed to load product details', 'error');
        }
    }

    renderProductModal(product, reviews) {
        document.getElementById('product-modal-title').textContent = product.name;
        
        const modalBody = document.getElementById('product-modal-body');
        modalBody.innerHTML = `
            <div class="row">
                <div class="col-md-6">
                    <img src="${product.imageUrl || 'https://via.placeholder.com/400x400?text=No+Image'}" 
                         class="product-detail-image" alt="${product.name}">
                </div>
                <div class="col-md-6">
                    <div class="product-detail-price">$${product.price.toFixed(2)}</div>
                    <div class="product-detail-description">${product.description || 'No description available'}</div>
                    
                    <div class="mb-4">
                        <span class="stock-badge ${this.getStockClass(product.stockQuantity)}">
                            ${this.getStockText(product.stockQuantity)}
                        </span>
                    </div>
                    
                    <div class="mb-4">
                        <button class="btn btn-primary btn-lg w-100 add-to-cart-btn" 
                                data-product-id="${product.id}"
                                ${product.stockQuantity <= 0 ? 'disabled' : ''}>
                            <i class="bi bi-cart-plus me-2"></i>
                            ${product.stockQuantity <= 0 ? 'Out of Stock' : 'Add to Cart'}
                        </button>
                    </div>
                    
                    <hr>
                    
                    <h5>Reviews (${reviews.length})</h5>
                    <div class="reviews-section">
                        ${reviews.length === 0 ? 
                            '<p class="text-muted">No reviews yet. Be the first to review!</p>' :
                            reviews.map(review => `
                                <div class="review-item">
                                    <div class="d-flex justify-content-between align-items-start">
                                        <div>
                                            <div class="review-user">${review.user.firstName} ${review.user.lastName}</div>
                                            <div class="review-rating">${'★'.repeat(review.rating)}${'☆'.repeat(5 - review.rating)}</div>
                                        </div>
                                        <div class="review-date">${new Date(review.createdAt).toLocaleDateString()}</div>
                                    </div>
                                    ${review.comment ? `<div class="mt-2">${review.comment}</div>` : ''}
                                </div>
                            `).join('')
                        }
                    </div>
                    
                    ${this.loggedIn ? `
                        <hr>
                        <h5>Leave a Review</h5>
                        <form id="review-form">
                            <div class="mb-3">
                                <label for="rating" class="form-label">Rating</label>
                                <select class="form-select" id="rating" required>
                                    <option value="">Select rating</option>
                                    <option value="5">5 Stars</option>
                                    <option value="4">4 Stars</option>
                                    <option value="3">3 Stars</option>
                                    <option value="2">2 Stars</option>
                                    <option value="1">1 Star</option>
                                </select>
                            </div>
                            <div class="mb-3">
                                <label for="comment" class="form-label">Comment</label>
                                <textarea class="form-control" id="comment" rows="3" placeholder="Share your thoughts..."></textarea>
                            </div>
                            <button type="submit" class="btn btn-primary">Submit Review</button>
                        </form>
                    ` : `
                        <div class="alert alert-info">
                            <i class="bi bi-info-circle me-2"></i>
                            Please <a href="#" onclick="app.showModal('login-modal')">log in</a> to leave a review.
                        </div>
                    `}
                </div>
            </div>
        `;

        // Add event listener for review form
        const reviewForm = document.getElementById('review-form');
        if (reviewForm) {
            reviewForm.addEventListener('submit', (e) => this.handleReviewSubmit(e, product.id));
        }

        // Add event listener for add to cart in modal
        modalBody.addEventListener('click', (e) => {
            if (e.target.classList.contains('add-to-cart-btn')) {
                const productId = parseInt(e.target.dataset.productId);
                this.addToCart(productId);
            }
        });
    }

    async handleReviewSubmit(event, productId) {
        event.preventDefault();
        
        const rating = document.getElementById('rating').value;
        const comment = document.getElementById('comment').value;

        if (!rating) {
            this.showNotification('Please select a rating', 'error');
            return;
        }

        try {
            await this.apiCall(`/products/${productId}/reviews`, {
                method: 'POST',
                body: JSON.stringify({ rating: parseInt(rating), comment }),
            });

            this.showNotification('Review submitted successfully!', 'success');
            this.showProductDetails(productId); // Refresh the modal
        } catch (error) {
            this.showNotification('Failed to submit review', 'error');
        }
    }

    // UI Helper Methods
    showLoading(show) {
        const spinner = document.getElementById('loading-spinner');
        const productList = document.getElementById('product-list');
        
        if (show) {
            spinner.style.display = 'block';
            productList.style.display = 'none';
        } else {
            spinner.style.display = 'none';
            productList.style.display = 'block';
        }
    }

    showNoProducts() {
        document.getElementById('product-list').innerHTML = '';
        document.getElementById('no-products').style.display = 'block';
        document.getElementById('pagination').innerHTML = '';
    }

    updateProductCount(total) {
        document.getElementById('product-count').textContent = `${total} products found`;
        document.getElementById('no-products').style.display = 'none';
    }

    updateLoginButton() {
        const button = document.getElementById('login-button');
        if (this.loggedIn) {
            button.innerHTML = '<i class="bi bi-box-arrow-right me-1"></i>Logout';
            button.onclick = () => this.handleLogout();
        } else {
            button.innerHTML = '<i class="bi bi-person me-1"></i>Login';
            button.onclick = () => this.showModal('login-modal');
        }
    }

    showModal(modalId) {
        const modal = new bootstrap.Modal(document.getElementById(modalId));
        modal.show();
    }

    hideModal(modalId) {
        const modal = bootstrap.Modal.getInstance(document.getElementById(modalId));
        if (modal) {
            modal.hide();
        }
    }

    showLoginForm(event) {
        if (event) event.preventDefault();
        document.getElementById('login-form').style.display = 'block';
        document.getElementById('register-form').style.display = 'none';
    }

    showRegisterForm(event) {
        if (event) event.preventDefault();
        document.getElementById('login-form').style.display = 'none';
        document.getElementById('register-form').style.display = 'block';
    }

    handleLoginClick() {
        if (this.loggedIn) {
            this.handleLogout();
        } else {
            this.showModal('login-modal');
        }
    }

    clearForm(formId) {
        document.getElementById(formId).reset();
    }

    showNotification(message, type = 'info') {
        const toast = document.getElementById('notification-toast');
        const toastMessage = document.getElementById('toast-message');
        const toastHeader = toast.querySelector('.toast-header i');
        
        // Set message
        toastMessage.textContent = message;
        
        // Set icon and color based on type
        toastHeader.className = `bi me-2`;
        switch (type) {
            case 'success':
                toastHeader.classList.add('bi-check-circle-fill', 'text-success');
                break;
            case 'error':
                toastHeader.classList.add('bi-exclamation-triangle-fill', 'text-danger');
                break;
            case 'warning':
                toastHeader.classList.add('bi-exclamation-circle-fill', 'text-warning');
                break;
            default:
                toastHeader.classList.add('bi-info-circle-fill', 'text-primary');
        }
        
        // Show toast
        const bsToast = new bootstrap.Toast(toast);
        bsToast.show();
    }

    // Utility Methods
    getStockClass(quantity) {
        if (quantity <= 0) return 'out-of-stock';
        if (quantity < 10) return 'low-stock';
        return 'in-stock';
    }

    getStockText(quantity) {
        if (quantity <= 0) return 'Out of Stock';
        if (quantity < 10) return 'Low Stock';
        return 'In Stock';
    }

    debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    }
}

// Initialize the application
const app = new GoCommerceApp();

// Global functions for inline event handlers
window.app = app;