# Hybrid Salesforce RAG Gateway

This project implements a high-performance, microservices-based API Gateway pattern for an AI Retrieval-Augmented Generation (RAG) system targeting Salesforce knowledge. It consists of two main services designed for production readiness and high scalability.

## Architecture & Components

### 1. Go API Gateway (`/gateway`)
A robust, high-performance gateway written in Go that serves as the entry point for clients.
- **JWT Authentication**: Validates standard Bearer tokens via middleware before processing queries.
- **Rate Limiting**: Protects downstream services by implementing IP-based rate limiting backed by Redis.
- **Response Caching**: Caches identical questions in Redis to avoid hitting expensive LLM and Vector DB APIs unnecessarily.

### 2. Python RAG Service (`/rag_service`)
An AI integration microservice written in Python using FastAPI.
- **Vector Search Mock**: Simulates querying an external vector database (like Pinecone or ChromaDB) for Salesforce-related context.
- **LLM Mock**: Simulates an integration with a large language model (like OpenAI) to generate final answers based on context.

### 3. Redis
Used by the Go Gateway as an in-memory data store for both the rate-limiting counters and caching the RAG responses.

## Development & Usage

The project relies on Docker and Docker Compose for easy deployment. A `Makefile` is provided to simplify operations.

### Useful Commands

- `make build`: Build the Docker images for the gateway and RAG service.
- `make up`: Start all services (Gateway, RAG Service, Redis) in the background.
- `make down`: Stop and remove the containers.
- `make test-go`: Run unit tests for the Go Gateway component.
- `make test-python`: Run Pytest suite for the Python RAG component.
- `make lint-go`: Run golangci-lint.
- `make lint-python`: Run flake8.

### Testing the Endpoints

Once the services are running (`make up`), the Gateway is accessible at `http://localhost:8080`.

**Send a question:**
```bash
curl -X POST http://localhost:8080/api/v1/ask \
  -H "Authorization: Bearer <your_jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{"query": "How do I bypass Salesforce API limits?"}'
```

The gateway will enforce the rate limit, validate your token, check Redis for a cached response, and if not found, forward the request to the Python RAG service on port 8000.
