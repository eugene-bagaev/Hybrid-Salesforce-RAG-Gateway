import logging
from fastapi import FastAPI, HTTPException
from src.models.schemas import AskRequest, AskResponse
from src.rag.service import RAGService

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(name)s - %(levelname)s - %(message)s")

app = FastAPI(title="Python RAG Service")
rag_service = RAGService()


@app.get("/health")
async def health_check():
    return {"status": "ok"}


@app.post("/ask", response_model=AskResponse)
async def ask(request: AskRequest):
    if not request.query:
        raise HTTPException(status_code=400, detail="Query is required")

    try:
        answer = await rag_service.generate_answer(request.query)
        return AskResponse(answer=answer)
    except Exception as e:
        logging.error(f"Error processing query: {e}")
        raise HTTPException(status_code=500, detail="Internal server error")
