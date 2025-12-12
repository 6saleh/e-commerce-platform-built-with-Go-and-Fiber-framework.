// Admin Panel JavaScript
class AdminApp {
    constructor() {
        this.currentSection = 'dashboard';
        this.currentData = {};
        this.charts = {};
        
        this.init();
    }

    init() {
        this.setupEventListeners();
        this.loadDashboard();
    }

    setupEventListeners() {
        // Sidebar navigation
        document.querySelectorAll('.sidebar .nav-link').forEach(link => {
            link.addEventListener('click', (e) => {
                e.preventDefault();
                const section = e.target.closest('[data-section]').dataset.section;
                this.showSection(section);
            });
        });

        // Form submissions
        document.getElementById('addProductForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.addProduct();
        });

        document.getElementById('editProductForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.updateProduct();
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
            const response = await fetch(`/admin${endpoint}`, config);
            
            if (!response.ok) {
                const error = await response.json();
                throw new Error(error.error || 'Request failed');
            }
            
            return await response.json();
        } catch (error) {
            console.error('Admin API Error:', error);
            this.showNotification(error.message, 'error');
            throw error;
        }
    }

    // Navigation
    showSection(section) {
        // Update active nav link
        document.querySelectorAll('.sidebar .nav-link').forEach(link => {
            link.classList.remove('active');
        });
        document.querySelector(`[data-section="${section}"]`).classList.add('active');

        // Hide all sections
        document.querySelectorAll('[id$="-section"]').forEach(sec => {
            sec.style.display = 'none';
        });

        // Show selected section
        document.getElementById(`${section}-section`).style.display = 'block';

        // Update page title
        const titles = {
            dashboard: 'Dashboard',
            products: 'Products',
            orders: 'Orders',
            users: 'Users',
            categories: 'Categories'
        };
        document.getElementById('page-title').textContent = titles[section];

        this.currentSection = section;

        // Load section data
        switch (section) {
            case 'dashboard':
                this.loadDashboard();
                break;
            case 'products':
                this.loadProducts();
                break;
            case 'orders':
                this.loadOrders();
                break;
            case 'users':
                this.loadUsers();
                break;
            case 'categories':
                this.loadCategories();
                break;
        }
    }

    // Dashboard
    async loadDashboard() {
        try {
            const stats = await this.apiCall('/dashboard');
            this.updateStats(stats);
            this.loadRecentOrders();
            this.initCharts();
        } catch (error) {
            console.error('Failed to load dashboard:', error);
        }
    }

    updateStats(stats) {
        document.getElementById('stat-products').textContent = stats.totalProducts;
        document.getElementById('stat-orders').textContent = stats.totalOrders;
        document.getElementById('stat-users').textContent = stats.totalUsers;
        document.getElementById('stat-revenue').textContent = `$${stats.totalRevenue.toFixed(2)}`;
    }

    async loadRecentOrders() {
        try {
            const orders = await this.apiCall('/orders');
            const recentOrders = orders.slice(0, 5);
            
            const tbody = document.getElementById('recent-orders');
            tbody.innerHTML = recentOrders.map(order => `
                <tr>
                    <td>#${order.id}</td>
                    <td>${order.user.firstName} ${order.user.lastName}</td>
                    <td>$${order.totalAmount.toFixed(2)}</td>
                    <td><span class="badge bg-${this.getStatusColor(order.status)}">${order.status}</span></td>
                    <td>${new Date(order.createdAt).toLocaleDateString()}</td>
                    <td>
                        <button class="btn btn-sm btn-outline-primary" onclick="adminApp.viewOrder(${order.id})">
                            View
                        </button>
                    </td>
                </tr>
            `).join('');
        } catch (error) {
            console.error('Failed to load recent orders:', error);
        }
    }

    initCharts() {
        // Sales Chart (placeholder data)
        const salesCtx = document.getElementById('salesChart').getContext('2d');
        this.charts.sales = new Chart(salesCtx, {
            type: 'line',
            data: {
                labels: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun'],
                datasets: [{
                    label: 'Sales',
                    data: [12000, 19000, 15000, 25000, 22000, 30000],
                    borderColor: '#0d6efd',
                    backgroundColor: 'rgba(13, 110, 253, 0.1)',
                    tension: 0.4
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                scales: {
                    y: {
                        beginAtZero: true
                    }
                }
            }
        });

        // Order Status Chart (placeholder data)
        const statusCtx = document.getElementById('orderStatusChart').getContext('2d');
        this.charts.status = new Chart(statusCtx, {
            type: 'doughnut',
            data: {
                labels: ['Pending', 'Processing', 'Shipped', 'Delivered'],
                datasets: [{
                    data: [12, 8, 15, 25],
                    backgroundColor: [
                        '#ffc107',
                        '#0dcaf0',
                        '#0d6efd',
                        '#198754'
                    ]
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false
            }
        });
    }

    // Products
    async loadProducts() {
        try {
            const products = await this.apiCall('/products');
            this.renderProducts(products);
            this.loadCategoriesForSelect();
        } catch (error) {
            console.error('Failed to load products:', error);
        }
    }

    renderProducts(products) {
        const tbody = document.getElementById('products-table');
        tbody.innerHTML = products.map(product => `
            <tr>
                <td>${product.id}</td>
                <td>
                    <img src="${product.imageUrl || 'https://via.placeholder.com/40x40?text=No+Image'}" 
                         width="40" height="40" class="rounded" alt="${product.name}">
                </td>
                <td>${product.name}</td>
                <td>${product.category ? product.category.name : 'N/A'}</td>
                <td>$${product.price.toFixed(2)}</td>
                <td>
                    <span class="badge bg-${product.stockQuantity < 10 ? 'warning' : 'success'}">
                        ${product.stockQuantity}
                    </span>
                </td>
                <td>
                    <span class="badge bg-${product.isActive ? 'success' : 'secondary'}">
                        ${product.isActive ? 'Active' : 'Inactive'}
                    </span>
                </td>
                <td>
                    <div class="btn-group btn-group-sm">
                        <button class="btn btn-outline-primary" onclick="adminApp.editProduct(${product.id})">
                            <i class="bi bi-pencil"></i>
                        </button>
                        <button class="btn btn-outline-danger" onclick="adminApp.deleteProduct(${product.id})">
                            <i class="bi bi-trash"></i>
                        </button>
                    </div>
                </td>
            </tr>
        `).join('');
    }

    async loadCategoriesForSelect() {
        try {
            const categories = await this.apiCall('/categories');
            const select = document.getElementById('productCategory');
            const editSelect = document.getElementById('editProductCategory');
            
            const options = categories.map(cat => 
                `<option value="${cat.id}">${cat.name}</option>`
            ).join('');
            
            select.innerHTML = '<option value="">Select Category</option>' + options;
            editSelect.innerHTML = '<option value="">Select Category</option>' + options;
        } catch (error) {
            console.error('Failed to load categories:', error);
        }
    }

    showAddProductModal() {
        document.getElementById('addProductForm').reset();
        new bootstrap.Modal(document.getElementById('addProductModal')).show();
    }

    async addProduct() {
        const formData = {
            name: document.getElementById('productName').value,
            description: document.getElementById('productDescription').value,
            price: parseFloat(document.getElementById('productPrice').value),
            imageUrl: document.getElementById('productImage').value,
            categoryId: parseInt(document.getElementById('productCategory').value),
            stockQuantity: parseInt(document.getElementById('productStock').value)
        };

        try {
            await this.apiCall('/products', {
                method: 'POST',
                body: JSON.stringify(formData)
            });

            this.showNotification('Product added successfully!', 'success');
            bootstrap.Modal.getInstance(document.getElementById('addProductModal')).hide();
            this.loadProducts();
        } catch (error) {
            this.showNotification('Failed to add product', 'error');
        }
    }

    async editProduct(productId) {
        try {
            const products = await this.apiCall('/products');
            const product = products.find(p => p.id === productId);
            
            if (!product) {
                this.showNotification('Product not found', 'error');
                return;
            }

            // Populate edit form
            document.getElementById('editProductId').value = product.id;
            document.getElementById('editProductName').value = product.name;
            document.getElementById('editProductDescription').value = product.description || '';
            document.getElementById('editProductPrice').value = product.price;
            document.getElementById('editProductImage').value = product.imageUrl || '';
            document.getElementById('editProductCategory').value = product.categoryId;
            document.getElementById('editProductStock').value = product.stockQuantity;
            document.getElementById('editProductActive').checked = product.isActive;

            new bootstrap.Modal(document.getElementById('editProductModal')).show();
        } catch (error) {
            this.showNotification('Failed to load product', 'error');
        }
    }

    async updateProduct() {
        const productId = document.getElementById('editProductId').value;
        const formData = {
            name: document.getElementById('editProductName').value,
            description: document.getElementById('editProductDescription').value,
            price: parseFloat(document.getElementById('editProductPrice').value),
            imageUrl: document.getElementById('editProductImage').value,
            categoryId: parseInt(document.getElementById('editProductCategory').value),
            stockQuantity: parseInt(document.getElementById('editProductStock').value),
            isActive: document.getElementById('editProductActive').checked
        };

        try {
            await this.apiCall(`/products/${productId}`, {
                method: 'PUT',
                body: JSON.stringify(formData)
            });

            this.showNotification('Product updated successfully!', 'success');
            bootstrap.Modal.getInstance(document.getElementById('editProductModal')).hide();
            this.loadProducts();
        } catch (error) {
            this.showNotification('Failed to update product', 'error');
        }
    }

    async deleteProduct(productId) {
        if (!confirm('Are you sure you want to delete this product?')) {
            return;
        }

        try {
            await this.apiCall(`/products/${productId}`, {
                method: 'DELETE'
            });

            this.showNotification('Product deleted successfully!', 'success');
            this.loadProducts();
        } catch (error) {
            this.showNotification('Failed to delete product', 'error');
        }
    }

    // Orders
    async loadOrders() {
        try {
            const orders = await this.apiCall('/orders');
            this.renderOrders(orders);
        } catch (error) {
            console.error('Failed to load orders:', error);
        }
    }

    renderOrders(orders) {
        const tbody = document.getElementById('orders-table');
        tbody.innerHTML = orders.map(order => `
            <tr>
                <td>#${order.id}</td>
                <td>${order.user.firstName} ${order.user.lastName}</td>
                <td>$${order.totalAmount.toFixed(2)}</td>
                <td>
                    <select class="form-select form-select-sm" onchange="adminApp.updateOrderStatus(${order.id}, this.value)">
                        <option value="pending" ${order.status === 'pending' ? 'selected' : ''}>Pending</option>
                        <option value="processing" ${order.status === 'processing' ? 'selected' : ''}>Processing</option>
                        <option value="shipped" ${order.status === 'shipped' ? 'selected' : ''}>Shipped</option>
                        <option value="delivered" ${order.status === 'delivered' ? 'selected' : ''}>Delivered</option>
                        <option value="cancelled" ${order.status === 'cancelled' ? 'selected' : ''}>Cancelled</option>
                    </select>
                </td>
                <td>
                    <span class="badge bg-${this.getPaymentStatusColor(order.paymentStatus)}">
                        ${order.paymentStatus}
                    </span>
                </td>
                <td>${new Date(order.createdAt).toLocaleDateString()}</td>
                <td>
                    <button class="btn btn-sm btn-outline-primary" onclick="adminApp.viewOrder(${order.id})">
                        View
                    </button>
                </td>
            </tr>
        `).join('');
    }

    async updateOrderStatus(orderId, status) {
        try {
            await this.apiCall(`/orders/${orderId}`, {
                method: 'PUT',
                body: JSON.stringify({ status })
            });

            this.showNotification('Order status updated successfully!', 'success');
        } catch (error) {
            this.showNotification('Failed to update order status', 'error');
        }
    }

    viewOrder(orderId) {
        // Implement order detail view
        this.showNotification('Order detail view coming soon!', 'info');
    }

    // Users
    async loadUsers() {
        try {
            const users = await this.apiCall('/users');
            this.renderUsers(users);
        } catch (error) {
            console.error('Failed to load users:', error);
        }
    }

    renderUsers(users) {
        const tbody = document.getElementById('users-table');
        tbody.innerHTML = users.map(user => `
            <tr>
                <td>${user.id}</td>
                <td>${user.username}</td>
                <td>${user.email}</td>
                <td>${user.firstName} ${user.lastName}</td>
                <td>
                    <span class="badge bg-${user.isAdmin ? 'danger' : 'primary'}">
                        ${user.isAdmin ? 'Admin' : 'User'}
                    </span>
                </td>
                <td>
                    <span class="badge bg-${user.isActive ? 'success' : 'secondary'}">
                        ${user.isActive ? 'Active' : 'Inactive'}
                    </span>
                </td>
                <td>${new Date(user.createdAt).toLocaleDateString()}</td>
                <td>
                    <button class="btn btn-sm btn-outline-primary" onclick="adminApp.viewUser(${user.id})">
                        View
                    </button>
                </td>
            </tr>
        `).join('');
    }

    viewUser(userId) {
        // Implement user detail view
        this.showNotification('User detail view coming soon!', 'info');
    }

    // Categories
    async loadCategories() {
        try {
            const categories = await this.apiCall('/categories');
            this.renderCategories(categories);
        } catch (error) {
            console.error('Failed to load categories:', error);
        }
    }

    renderCategories(categories) {
        const tbody = document.getElementById('categories-table');
        tbody.innerHTML = categories.map(category => `
            <tr>
                <td>${category.id}</td>
                <td>${category.name}</td>
                <td>${category.description || 'No description'}</td>
                <td>
                    <span class="badge bg-info">0</span>
                </td>
                <td>
                    <div class="btn-group btn-group-sm">
                        <button class="btn btn-outline-primary" onclick="adminApp.editCategory(${category.id})">
                            <i class="bi bi-pencil"></i>
                        </button>
                        <button class="btn btn-outline-danger" onclick="adminApp.deleteCategory(${category.id})">
                            <i class="bi bi-trash"></i>
                        </button>
                    </div>
                </td>
            </tr>
        `).join('');
    }

    showAddCategoryModal() {
        // Implement add category modal
        this.showNotification('Add category functionality coming soon!', 'info');
    }

    editCategory(categoryId) {
        // Implement edit category
        this.showNotification('Edit category functionality coming soon!', 'info');
    }

    deleteCategory(categoryId) {
        // Implement delete category
        this.showNotification('Delete category functionality coming soon!', 'info');
    }

    // Utility Methods
    getStatusColor(status) {
        const colors = {
            pending: 'warning',
            processing: 'info',
            shipped: 'primary',
            delivered: 'success',
            cancelled: 'danger'
        };
        return colors[status] || 'secondary';
    }

    getPaymentStatusColor(status) {
        const colors = {
            pending: 'warning',
            paid: 'success',
            failed: 'danger',
            refunded: 'info'
        };
        return colors[status] || 'secondary';
    }

    showNotification(message, type = 'info') {
        const toast = document.getElementById('admin-toast');
        const toastMessage = document.getElementById('admin-toast-message');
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

    logout() {
        if (confirm('Are you sure you want to logout?')) {
            window.location.href = '/';
        }
    }
}

// Initialize the admin app
const adminApp = new AdminApp();