
document.addEventListener('DOMContentLoaded', () => {
    const productList = document.getElementById('product-list');
    const cartButton = document.getElementById('cart-button');
    const cartModal = new bootstrap.Modal(document.getElementById('cart-modal'));
    const cartItems = document.getElementById('cart-items');
    const cartCount = document.getElementById('cart-count');
    const cartTotal = document.getElementById('cart-total');
    const loginButton = document.getElementById('login-button');
    const loginModal = new bootstrap.Modal(document.getElementById('login-modal'));
    const loginForm = document.getElementById('login-form');
    const registerForm = document.getElementById('register-form');
    const showRegister = document.getElementById('show-register');
    const showLogin = document.getElementById('show-login');
    const ordersButton = document.getElementById('orders-button');
    const ordersModal = new bootstrap.Modal(document.getElementById('orders-modal'));
    const orderList = document.getElementById('order-list');
    const checkoutButton = document.getElementById('checkout-button');
    const searchBar = document.getElementById('search-bar');
    const categoryFilter = document.getElementById('category-filter');
    const productModal = new bootstrap.Modal(document.getElementById('product-modal'));
    const productModalTitle = document.getElementById('product-modal-title');
    const productModalBody = document.getElementById('product-modal-body');

    let cartId = localStorage.getItem('cartId');
    let loggedIn = false;
    let userId = null;

    // Function to check login status
    const checkLoginStatus = async () => {
        const response = await fetch('/api/me');
        const data = await response.json();
        loggedIn = data.loggedIn;
        if (loggedIn) {
            userId = data.userID;
            loginButton.textContent = 'Logout';
        } else {
            userId = null;
            loginButton.textContent = 'Login';
        }
    };

    // Function to get or create a cart
    const getOrCreateCart = async () => {
        if (cartId) {
            return cartId;
        }
        const response = await fetch('/api/cart', { method: 'POST' });
        const data = await response.json();
        cartId = data.id;
        localStorage.setItem('cartId', cartId);
        return cartId;
    };

    // Function to fetch and display products
    const fetchProducts = async (searchTerm = '', categoryId = '') => {
        // Show loading state
        productList.innerHTML = '<div class="col-12 text-center"><div class="spinner-border text-primary" role="status"><span class="visually-hidden">Loading...</span></div></div>';
        
        const response = await fetch(`/api/products?search=${searchTerm}&category=${categoryId}`);
        const products = await response.json();

        productList.innerHTML = '';

        if (products && products.length > 0) {
            document.getElementById('product-count').textContent = products.length;
            products.forEach((product, index) => {
                const productCard = document.createElement('div');
                productCard.className = 'col-md-4 mb-4 fade-in';
                productCard.style.animationDelay = `${index * 0.1}s`;
                productCard.innerHTML = `
                    <div class="card product-card h-100" data-product-id="${product.id}">
                        <img src="${product.imageUrl}" class="card-img-top" alt="${product.name}" loading="lazy">
                        <div class="card-body d-flex flex-column">
                            <h5 class="card-title">${product.name}</h5>
                            <p class="card-text text-muted flex-grow-1">${product.description}</p>
                            <div class="d-flex justify-content-between align-items-center mt-auto">
                                <span class="h5 text-primary mb-0">$${product.price.toFixed(2)}</span>
                                <button class="btn btn-primary add-to-cart-btn" data-product-id="${product.id}">
                                    <i class="bi bi-cart-plus me-1"></i>Add to Cart
                                </button>
                            </div>
                        </div>
                    </div>
                `;
                productList.appendChild(productCard);
            });
        } else {
            productList.innerHTML = `
                <div class="col-12 text-center py-5">
                    <i class="bi bi-search display-1 text-muted"></i>
                    <h3 class="text-muted mt-3">No products found</h3>
                    <p class="text-muted">Try adjusting your search or filter criteria</p>
                </div>
            `;
            document.getElementById('product-count').textContent = '0';
        }
    };

    // Function to fetch and display categories
    const fetchCategories = async () => {
        const response = await fetch('/api/categories');
        const categories = await response.json();

        if (categories) {
            categories.forEach(category => {
                const option = document.createElement('option');
                option.value = category.id;
                option.textContent = category.name;
                categoryFilter.appendChild(option);
            });
        }
    };

    // Event delegation for product list
    productList.addEventListener('click', async (e) => {
        console.log("Product list clicked");
        if (e.target.classList.contains('add-to-cart-btn')) {
            console.log("Add to cart button clicked");
            const productId = e.target.dataset.productId;
            const cartId = await getOrCreateCart();
            const response = await fetch(`/api/cart/${cartId}/items`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ productId: parseInt(productId), quantity: 1 })
            });
            if (response.ok) {
                updateCartCount();
            }
        } else if (e.target.closest('.product-card')) {
            console.log("Product card clicked");
            const productId = e.target.closest('.product-card').dataset.productId;
            renderProductDetails(productId);
            productModal.show();
        }
    });

    // Function to update cart count
    const updateCartCount = async () => {
        const cartId = await getOrCreateCart();
        const response = await fetch(`/api/cart/${cartId}`);
        const cart = await response.json();
        cartCount.textContent = cart.items ? cart.items.length : 0;
    };

    // Show/hide cart modal
    cartButton.addEventListener('click', () => {
        renderCartItems();
        cartModal.show();
    });

    // Show/hide login modal
    loginButton.addEventListener('click', () => {
        if (loggedIn) {
            // Logout
            fetch('/api/logout', { method: 'POST' }).then(() => {
                loggedIn = false;
                userId = null;
                loginButton.textContent = 'Login';
            });
        } else {
            loginModal.show();
        }
    });

    // Show/hide orders modal
    ordersButton.addEventListener('click', () => {
        if (!loggedIn) {
            alert('You must be logged in to view your orders.');
            loginModal.show();
            return;
        }
        renderOrderHistory();
        ordersModal.show();
    });

    // Switch between login and register forms
    showRegister.addEventListener('click', (e) => {
        e.preventDefault();
        loginForm.style.display = 'none';
        registerForm.style.display = 'block';
    });

    showLogin.addEventListener('click', (e) => {
        e.preventDefault();
        registerForm.style.display = 'none';
        loginForm.style.display = 'block';
    });

    // Handle login form submission
    loginForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const username = document.getElementById('login-username').value;
        const password = document.getElementById('login-password').value;

        const response = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        if (response.ok) {
            alert('Login successful!');
            checkLoginStatus();
            loginModal.hide();
        } else {
            alert('Invalid credentials');
        }
    });

    // Handle register form submission
    registerForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const username = document.getElementById('register-username').value;
        const password = document.getElementById('register-password').value;

        const response = await fetch('/api/register', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        if (response.ok) {
            alert('Registration successful! Please log in.');
            registerForm.style.display = 'none';
            loginForm.style.display = 'block';
        } else {
            alert('Registration failed.');
        }
    });

    // Handle checkout
    checkoutButton.addEventListener('click', async () => {
        if (!loggedIn) {
            alert('You must be logged in to checkout.');
            loginModal.show();
            return;
        }

        const cartIdVal = await getOrCreateCart();
        const response = await fetch('/api/orders', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ cartId: parseInt(cartIdVal) })
        });

        if (response.ok) {
            alert('Order placed successfully!');
            cartModal.hide();
            localStorage.removeItem('cartId');
            cartId = null;
            updateCartCount();
        } else {
            alert('Failed to place order.');
        }
    });

    // Handle search and filter
    searchBar.addEventListener('input', (e) => {
        fetchProducts(e.target.value, categoryFilter.value);
    });

    categoryFilter.addEventListener('change', (e) => {
        fetchProducts(searchBar.value, e.target.value);
    });

    // Function to render product details
    const renderProductDetails = async (productId) => {
        console.log(`Rendering product details for product ID: ${productId}`);
        const response = await fetch(`/api/products/${productId}`);
        const product = await response.json();

        productModalTitle.textContent = product.name;

        const reviewsResponse = await fetch(`/api/products/${productId}/reviews`);
        const reviews = await reviewsResponse.json();

        let reviewsHTML = '<h5>Reviews</h5>';
        if (reviews) {
            reviews.forEach(review => {
                reviewsHTML += `
                    <div class="mb-2">
                        <strong>User ${review.userId}</strong> - ${review.rating}/5
                        <p>${review.comment}</p>
                    </div>
                `;
            });
        }

        productModalBody.innerHTML = `
            <div class="row">
                <div class="col-md-6">
                    <img src="${product.imageUrl}" class="img-fluid" alt="${product.name}">
                </div>
                <div class="col-md-6">
                    <p>${product.description}</p>
                    <p><b>$${product.price.toFixed(2)}</b></p>
                    <hr>
                    ${reviewsHTML}
                    <hr>
                    <h5>Leave a Review</h5>
                    <form id="review-form">
                        <div class="mb-3">
                            <label for="rating" class="form-label">Rating</label>
                            <select class="form-select" id="rating" required>
                                <option value="5">5 Stars</option>
                                <option value="4">4 Stars</option>
                                <option value="3">3 Stars</option>
                                <option value="2">2 Stars</option>
                                <option value="1">1 Star</option>
                            </select>
                        </div>
                        <div class="mb-3">
                            <label for="comment" class="form-label">Comment</label>
                            <textarea class="form-control" id="comment" rows="3"></textarea>
                        </div>
                        <button type="submit" class="btn btn-primary">Submit Review</button>
                    </form>
                </div>
            </div>
        `;

        const reviewForm = document.getElementById('review-form');
        reviewForm.addEventListener('submit', async (e) => {
            e.preventDefault();

            if (!loggedIn) {
                alert('You must be logged in to leave a review.');
                loginModal.show();
                return;
            }

            const rating = document.getElementById('rating').value;
            const comment = document.getElementById('comment').value;

            const response = await fetch(`/api/products/${productId}/reviews`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ rating: parseInt(rating), comment })
            });

            if (response.ok) {
                renderProductDetails(productId);
            } else {
                alert('Failed to submit review.');
            }
        });
    };

    // Function to render cart items
    const renderCartItems = async () => {
        const cartId = await getOrCreateCart();
        const response = await fetch(`/api/cart/${cartId}`);
        const cart = await response.json();

        cartItems.innerHTML = '';
        let total = 0;

        if (cart.items && cart.items.length > 0) {
            cart.items.forEach(item => {
                const cartItem = document.createElement('div');
                cartItem.className = 'cart-item';
                cartItem.innerHTML = `
                    <div class="row align-items-center">
                        <div class="col-md-2">
                            <img src="${item.product.imageUrl}" class="img-fluid rounded" alt="${item.product.name}" style="width: 60px; height: 60px; object-fit: cover;">
                        </div>
                        <div class="col-md-6">
                            <h6 class="mb-1">${item.product.name}</h6>
                            <small class="text-muted">$${item.product.price.toFixed(2)} each</small>
                        </div>
                        <div class="col-md-2 text-center">
                            <span class="badge bg-primary">${item.quantity}</span>
                        </div>
                        <div class="col-md-2 text-end">
                            <strong>$${(item.product.price * item.quantity).toFixed(2)}</strong>
                        </div>
                    </div>
                `;
                cartItems.appendChild(cartItem);
                total += item.product.price * item.quantity;
            });
        } else {
            cartItems.innerHTML = `
                <div class="text-center py-4">
                    <i class="bi bi-cart-x display-1 text-muted"></i>
                    <h5 class="text-muted mt-3">Your cart is empty</h5>
                    <p class="text-muted">Add some products to get started!</p>
                </div>
            `;
        }

        cartTotal.textContent = total.toFixed(2);
    };

    // Function to render order history
    const renderOrderHistory = async () => {
        const response = await fetch('/api/orders');
        const orders = await response.json();

        orderList.innerHTML = '';

        if (orders && orders.length > 0) {
            orders.forEach(order => {
                const orderDiv = document.createElement('div');
                orderDiv.className = 'accordion-item';

                let itemsHTML = '';
                let total = 0;
                order.items.forEach(item => {
                    itemsHTML += `
                        <div class="d-flex justify-content-between align-items-center py-2 border-bottom">
                            <span>Product ID ${item.productId}</span>
                            <span class="text-muted">${item.quantity} x $${item.price.toFixed(2)}</span>
                            <strong>$${(item.quantity * item.price).toFixed(2)}</strong>
                        </div>
                    `;
                    total += item.quantity * item.price;
                });

                const orderDate = new Date(order.createdAt).toLocaleDateString('en-US', {
                    year: 'numeric',
                    month: 'long',
                    day: 'numeric',
                    hour: '2-digit',
                    minute: '2-digit'
                });

                orderDiv.innerHTML = `
                    <h2 class="accordion-header">
                        <button class="accordion-button collapsed" type="button" data-bs-toggle="collapse" data-bs-target="#order-${order.id}">
                            <div class="d-flex justify-content-between align-items-center w-100 me-3">
                                <div>
                                    <i class="bi bi-receipt me-2"></i>
                                    <strong>Order #${order.id}</strong>
                                    <span class="text-muted ms-2">${orderDate}</span>
                                </div>
                                <span class="badge bg-success fs-6">$${total.toFixed(2)}</span>
                            </div>
                        </button>
                    </h2>
                    <div id="order-${order.id}" class="accordion-collapse collapse">
                        <div class="accordion-body">
                            <h6 class="mb-3"><i class="bi bi-list-ul me-2"></i>Order Items</h6>
                            ${itemsHTML}
                            <div class="mt-3 pt-3 border-top">
                                <div class="d-flex justify-content-between align-items-center">
                                    <strong>Total:</strong>
                                    <strong class="text-success fs-5">$${total.toFixed(2)}</strong>
                                </div>
                            </div>
                        </div>
                    </div>
                `;
                orderList.appendChild(orderDiv);
            });
        } else {
            orderList.innerHTML = `
                <div class="text-center py-5">
                    <i class="bi bi-bag-x display-1 text-muted"></i>
                    <h5 class="text-muted mt-3">No orders yet</h5>
                    <p class="text-muted">Start shopping to see your orders here!</p>
                </div>
            `;
        }
    };

    // Initial setup
    checkLoginStatus();
    fetchProducts();
    fetchCategories();
    updateCartCount();
});
