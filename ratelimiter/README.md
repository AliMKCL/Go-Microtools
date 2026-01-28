# Rate Limiter Microservice

A plug-and-play rate limiting microservice that provides flexible, production-ready rate limiting for any REST API. Built with Go, it runs as a standalone server and uses the token bucket algorithm to handle rate limiting across multiple scopes.

## Features

- **Multiple Rate Limiting Scopes**
  - **Per-User**: Limit individual users (e.g., 100 requests/hour per user)
  - **Global**: Limit total traffic across all users (e.g., 1000 requests/hour total)
  - **Per-Endpoint**: Limit specific API endpoints (e.g., 500 requests/hour for `/api/sync`)
  - **Custom**: Define custom scopes for API keys, resources, or special cases

- **Token Bucket Algorithm**: Allows bursts up to the capacity limit while maintaining average rate
- **Thread-Safe**: Uses Go's `sync.Map` and mutexes for concurrent request handling
- **Auto-Cleanup**: Removes inactive buckets after 24 hours to prevent memory leaks
- **Statistics & Monitoring**: Track allowed/denied requests, active buckets, and uptime
- **RESTful API**: Simple HTTP endpoints for checking limits, getting status, and resetting buckets

## How It Works

The rate limiter uses the **token bucket algorithm**:

1. Each unique combination of `scope`, `identifier`, and `endpoint` gets its own bucket
2. Buckets start with a full capacity of tokens (default: 100 tokens)
3. Each request consumes tokens (default: 1 token per request)
4. Tokens refill at a constant rate (default: 100 tokens/hour)
5. Requests are allowed only if sufficient tokens are available

**Key Generation**: `{scope}:{identifier}:{endpoint}`
- User scope: `user:user123:/api/sync`
- Global scope: `global:all:/api/data`
- Endpoint scope: `endpoint:all:/api/upload`

## Installation & Setup

### Prerequisites
- Go 1.16 or higher

### Running the Server

1. Clone or download this repository
2. Navigate to the project directory
3. Run the server:

```bash
go run .
```

The server will start on **port 8002** by default.

```
Starting Rate Limiter Microservice v1.0.0
Default configuration: 100 tokens capacity, 100 tokens per hour
Server listening on :8002
Visit http://localhost:8002 for API documentation
```

### Building a Binary

```bash
go build -o ratelimiter
./ratelimiter
```

## API Reference

### POST /check
Check if a request should be allowed based on rate limits.

**Request Body:**
```json
{
  "scope": "user",
  "identifier": "user123",
  "endpoint": "/api/sync",
  "tokens": 1
}
```

**Parameters:**
- `scope` (required): `"user"`, `"global"`, `"endpoint"`, or `"custom"`
- `identifier` (required): User ID, `"all"`, or custom identifier
- `endpoint` (required): API endpoint or resource name
- `tokens` (optional): Number of tokens to consume (default: 1)

**Response (200 OK - Allowed):**
```json
{
  "allowed": true,
  "remaining": 99,
  "limit": 100,
  "reset_after_seconds": 3600,
  "retry_after_seconds": 0
}
```

**Response (429 Too Many Requests - Denied):**
```json
{
  "allowed": false,
  "remaining": 0,
  "limit": 100,
  "reset_after_seconds": 3600,
  "retry_after_seconds": 36
}
```

### GET /status
Get the current status of a rate limit bucket without consuming tokens.

**Query Parameters:**
- `scope`: Scope type
- `identifier`: Identifier
- `endpoint`: Endpoint name

**Example:**
```
GET /status?scope=user&identifier=user123&endpoint=/api/sync
```

**Response (200 OK):**
```json
{
  "scope": "user",
  "identifier": "user123",
  "endpoint": "/api/sync",
  "remaining": 50,
  "limit": 100,
  "reset_after_seconds": 1800
}
```

### DELETE /reset
Reset a rate limit bucket to full capacity (admin operation).

**Query Parameters:**
- `scope`: Scope type
- `identifier`: Identifier
- `endpoint`: Endpoint name

**Example:**
```
DELETE /reset?scope=user&identifier=user123&endpoint=/api/sync
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Rate limit bucket reset successfully"
}
```

### GET /health
Health check and service statistics.

**Response (200 OK):**
```json
{
  "status": "healthy",
  "version": "1.0.0",
  "stats": {
    "total_requests": 1234,
    "allowed": 1200,
    "denied": 34,
    "active_buckets": 42,
    "uptime_seconds": 86400
  }
}
```

## Python Integration Examples

### Basic Usage with `requests`

```python
import requests

RATE_LIMITER_URL = "http://localhost:8002"

def check_rate_limit(user_id, endpoint, tokens=1):
    """
    Check if a request should be allowed for a specific user and endpoint.

    Args:
        user_id: The user's unique identifier
        endpoint: The API endpoint being accessed
        tokens: Number of tokens to consume (default: 1)

    Returns:
        dict: Rate limit response with 'allowed', 'remaining', etc.
    """
    response = requests.post(
        f"{RATE_LIMITER_URL}/check",
        json={
            "scope": "user",
            "identifier": user_id,
            "endpoint": endpoint,
            "tokens": tokens
        }
    )
    return response.json()

# Example usage
result = check_rate_limit("user123", "/api/sync")
if result["allowed"]:
    print(f"Request allowed! Remaining: {result['remaining']}/{result['limit']}")
else:
    print(f"Rate limited! Retry after {result['retry_after_seconds']} seconds")
```

### Flask Middleware Example

```python
from flask import Flask, request, jsonify
import requests
from functools import wraps

app = Flask(__name__)
RATE_LIMITER_URL = "http://localhost:8002"

def rate_limit(scope="user", tokens=1):
    """
    Decorator to add rate limiting to Flask routes.

    Args:
        scope: Rate limit scope ("user", "global", "endpoint", "custom")
        tokens: Number of tokens to consume
    """
    def decorator(f):
        @wraps(f)
        def decorated_function(*args, **kwargs):
            # Determine identifier based on scope
            if scope == "user":
                # Get user ID from authentication (example)
                identifier = request.headers.get("X-User-ID", "anonymous")
            elif scope == "global":
                identifier = "all"
            else:
                identifier = "all"

            # Check rate limit
            response = requests.post(
                f"{RATE_LIMITER_URL}/check",
                json={
                    "scope": scope,
                    "identifier": identifier,
                    "endpoint": request.path,
                    "tokens": tokens
                }
            )

            rate_data = response.json()

            # Add rate limit headers to response
            if not rate_data["allowed"]:
                return jsonify({
                    "error": "rate_limit_exceeded",
                    "message": f"Rate limit exceeded. Try again in {rate_data['retry_after_seconds']} seconds.",
                    "retry_after_seconds": rate_data["retry_after_seconds"]
                }), 429

            # Continue with the request
            return f(*args, **kwargs)

        return decorated_function
    return decorator

# Example protected endpoints
@app.route("/api/data")
@rate_limit(scope="user", tokens=1)
def get_data():
    return jsonify({"data": "This endpoint is rate limited per user"})

@app.route("/api/expensive")
@rate_limit(scope="global", tokens=5)
def expensive_operation():
    return jsonify({"data": "This consumes 5 tokens globally"})

if __name__ == "__main__":
    app.run(port=5000)
```

### FastAPI Dependency Example

```python
from fastapi import FastAPI, HTTPException, Depends, Request
import requests

app = FastAPI()
RATE_LIMITER_URL = "http://localhost:8002"

async def check_rate_limit_dependency(
    request: Request,
    scope: str = "user",
    tokens: int = 1
):
    """
    FastAPI dependency for rate limiting.
    """
    # Get user ID from request (example - adjust based on your auth)
    user_id = request.headers.get("X-User-ID", "anonymous")

    response = requests.post(
        f"{RATE_LIMITER_URL}/check",
        json={
            "scope": scope,
            "identifier": user_id,
            "endpoint": request.url.path,
            "tokens": tokens
        }
    )

    rate_data = response.json()

    if not rate_data["allowed"]:
        raise HTTPException(
            status_code=429,
            detail={
                "error": "rate_limit_exceeded",
                "retry_after_seconds": rate_data["retry_after_seconds"],
                "remaining": rate_data["remaining"]
            }
        )

    return rate_data

@app.get("/api/users")
async def get_users(rate_limit: dict = Depends(check_rate_limit_dependency)):
    return {"users": [], "rate_limit": rate_limit}
```

### Advanced: Global and Per-Endpoint Limiting

```python
import requests

RATE_LIMITER_URL = "http://localhost:8002"

def multi_scope_check(user_id, endpoint, tokens=1):
    """
    Check multiple rate limit scopes before allowing a request.
    """
    scopes = [
        {"scope": "user", "identifier": user_id},
        {"scope": "global", "identifier": "all"},
        {"scope": "endpoint", "identifier": "all"}
    ]

    for scope_config in scopes:
        response = requests.post(
            f"{RATE_LIMITER_URL}/check",
            json={
                **scope_config,
                "endpoint": endpoint,
                "tokens": tokens
            }
        )

        result = response.json()
        if not result["allowed"]:
            return {
                "allowed": False,
                "blocked_by": scope_config["scope"],
                "retry_after_seconds": result["retry_after_seconds"]
            }

    return {"allowed": True}

# Example usage
result = multi_scope_check("user123", "/api/upload", tokens=1)
if result["allowed"]:
    print("All rate limit checks passed!")
else:
    print(f"Blocked by {result['blocked_by']} scope. Retry after {result['retry_after_seconds']}s")
```

### Checking Status Without Consuming Tokens

```python
import requests

def get_rate_limit_status(user_id, endpoint):
    """
    Check remaining tokens without consuming any.
    """
    response = requests.get(
        "http://localhost:8002/status",
        params={
            "scope": "user",
            "identifier": user_id,
            "endpoint": endpoint
        }
    )
    return response.json()

# Example usage
status = get_rate_limit_status("user123", "/api/sync")
print(f"Remaining: {status['remaining']}/{status['limit']}")
print(f"Resets in: {status['reset_after_seconds']} seconds")
```

### Admin: Reset Rate Limits

```python
import requests

def reset_user_limit(user_id, endpoint):
    """
    Reset a user's rate limit bucket (admin operation).
    """
    response = requests.delete(
        "http://localhost:8002/reset",
        params={
            "scope": "user",
            "identifier": user_id,
            "endpoint": endpoint
        }
    )
    return response.json()

# Example usage
result = reset_user_limit("user123", "/api/sync")
print(result["message"])
```

## Configuration

Default settings are defined in `limiter.go:24-29`:
- **Capacity**: 100 tokens (maximum burst)
- **Refill Rate**: 100 tokens per hour

To modify defaults, edit the `DefaultConfig()` function:

```go
func DefaultConfig() Config {
    return Config{
        DefaultCapacity:   100,   // Max tokens
        DefaultRefillRate: 100,   // Tokens per hour
    }
}
```

## Use Cases

1. **API Rate Limiting**: Protect your API from abuse by limiting requests per user
2. **Resource Protection**: Limit access to expensive operations (database queries, file uploads)
3. **Fair Usage**: Ensure fair distribution of resources across all users
4. **DDoS Mitigation**: Global rate limiting to prevent service overload
5. **Tiered Access**: Use custom scopes for different subscription tiers

## Architecture

```
┌─────────────────┐
│   Your API      │
│  (Python/Node)  │
└────────┬────────┘
         │ HTTP
         ▼
┌─────────────────┐
│  Rate Limiter   │
│   (Port 8002)   │
└────────┬────────┘
         │
    ┌────┴────┐
    │ Buckets │
    │  Map    │
    └─────────┘
```

Each request to your API should first check with the rate limiter microservice. Based on the response, either allow or deny the request.
