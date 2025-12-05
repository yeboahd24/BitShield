# Fraud Engine Frontend Setup

A simple Angular frontend has been added to your fraud engine project! 🎉

## Quick Start

### Option 1: Development Server (Recommended for development)

```bash
# Navigate to frontend directory
cd frontend

# Install dependencies
npm install

# Start development server
npm start
# OR use the provided script
./start-dev.sh
```

The frontend will be available at: **http://localhost:4200**

### Option 2: Docker (Production-like)

```bash
# Build and run everything with Docker Compose
docker-compose up --build

# Frontend will be available at: http://localhost:4200
# Backend API at: http://localhost:8080
```

## What's Included

### 🏠 Dashboard
- System health overview
- Circuit breaker status
- Quick action buttons
- Real-time system metrics

### 🔍 Fraud Evaluation
- Test fraud detection with sample events
- JSON editor for custom events
- Real-time risk scoring results
- Pre-configured test scenarios:
  - High amount transactions
  - Normal transactions
  - Blacklisted users

### ⚙️ Rules Management
- Create and edit fraud detection rules
- Enable/disable rules
- Sample condition templates
- Pagination and filtering

### 🏥 Health Monitor
- Real-time system health monitoring
- Auto-refresh every 5 seconds
- Service dependency status
- System maintenance actions

## Sample Test Scenarios

### High Risk Transaction
```json
{
  "amount": 5000,
  "currency": "USD",
  "country": "RU",
  "user_id": "user123",
  "transaction_type": "payment",
  "merchant": "suspicious_merchant"
}
```

### Normal Transaction
```json
{
  "amount": 50,
  "currency": "USD",
  "country": "US",
  "user_id": "user456",
  "transaction_type": "payment",
  "merchant": "amazon"
}
```

## API Configuration

The frontend is configured to connect to your backend at `http://localhost:8080`. You can modify this in:

- **Development**: `frontend/src/environments/environment.ts`
- **Production**: `frontend/src/environments/environment.prod.ts`

## Features

- ✅ **Responsive Design** - Works on desktop and mobile
- ✅ **Real-time Updates** - Auto-refresh for health monitoring
- ✅ **Material Design** - Clean, modern UI
- ✅ **Error Handling** - Graceful error display
- ✅ **Loading States** - Visual feedback for all operations
- ✅ **Sample Data** - Pre-configured test scenarios

## Technology Stack

- **Angular 17** - Frontend framework
- **Angular Material** - UI components
- **RxJS** - Reactive programming
- **TypeScript** - Type-safe development

## Development

```bash
# Start development with hot reload
cd frontend
npm start

# Build for production
npm run build

# The build artifacts will be in dist/
```

## Troubleshooting

### Backend Connection Issues
1. Ensure your fraud engine backend is running on port 8080
2. Check the API URL in environment files
3. Verify CORS is properly configured in your Go backend

### Port Conflicts
- Frontend dev server: http://localhost:4200
- Backend API: http://localhost:8080
- If ports are taken, modify the ports in docker-compose.yml

### Dependencies Issues
```bash
# Clear node_modules and reinstall
cd frontend
rm -rf node_modules package-lock.json
npm install
```

## Next Steps

1. **🚀 Start the frontend**: `cd frontend && npm start`
2. **📊 Visit the dashboard**: http://localhost:4200
3. **🧪 Test fraud evaluation**: Use the Evaluate page
4. **⚙️ Manage rules**: Create your first fraud detection rule
5. **🏥 Monitor health**: Check system status in real-time

The frontend provides a complete interface for managing and testing your fraud detection system. You can now easily:

- Test fraud scenarios without curl commands
- Manage rules through a visual interface
- Monitor system health in real-time
- View evaluation results with clear risk indicators

Happy fraud detection! 🛡️