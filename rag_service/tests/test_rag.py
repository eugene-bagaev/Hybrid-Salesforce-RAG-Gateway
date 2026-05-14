from fastapi.testclient import TestClient
from main import app

client = TestClient(app)


def test_health_check():
    response = client.get("/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_ask_endpoint():
    response = client.post("/ask", json={"query": "salesforce"})
    assert response.status_code == 200
    data = response.json()
    assert "answer" in data
    assert "salesforce" in data["answer"].lower(
    ) or "simulated" in data["answer"].lower()


def test_ask_endpoint_empty_query():
    response = client.post("/ask", json={"query": ""})
    assert response.status_code == 400
    assert response.json()["detail"] == "Query is required"


def test_ask_endpoint_missing_query():
    response = client.post("/ask", json={})
    assert response.status_code == 422
