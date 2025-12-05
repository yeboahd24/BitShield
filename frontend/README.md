# Fraud Engine Frontend

A simple Angular frontend for the Fraud Engine API.

## Features

- **Dashboard**: System health overview and quick actions
- **Evaluate**: Test fraud detection with sample events
- **Rules Management**: Create, edit, and manage fraud detection rules
- **Health Monitor**: Real-time system health monitoring with auto-refresh

## Getting Started

### Prerequisites

- Node.js (v16 or higher)
- npm or yarn

### Installation

1. Install dependencies:
   ```bash
   cd frontend
   npm install
   ```

2. Start the development server:
   ```bash
   npm start
   ```

3. Open your browser to `http://localhost:4200`

### Configuration

The API endpoint is configured in `src/environments/environment.ts`:

```typescript
export const environment = {
  production: false,
  apiUrl: 'http://localhost:8080',  // Your fraud engine API
  apiTimeout: 30000
};
```

### Building for Production

```bash
npm run build
```

The build artifacts will be stored in the `dist/` directory.

## API Integration

This frontend integrates with the fraud engine backend API endpoints:

- `POST /evaluate` - Fraud evaluation
- `GET /rules` - List rules
- `POST /rules` - Create rule
- `PUT /rules/{id}` - Update rule
- `GET /health` - Health check
- `GET /circuit-breakers` - Circuit breaker status
- `GET /signals` - Available fraud signals
- `POST /cache/invalidate` - Cache management

## Components

### Dashboard
- System health overview
- Circuit breaker status
- Quick actions

### Evaluate
- Test fraud detection with custom events
- Pre-configured sample scenarios
- Real-time results with risk scoring

### Rules Management
- Create and edit fraud detection rules
- Enable/disable rules
- Sample condition templates
- Pagination support

### Health Monitor
- Real-time system status
- Service dependency monitoring
- Auto-refresh capabilities
- System maintenance actions

## Authentication

The frontend assumes the API uses JWT authentication. You may need to implement authentication flows based on your specific requirements.

## Browser Support

- Chrome (latest)
- Firefox (latest)
- Safari (latest)
- Edge (latest)