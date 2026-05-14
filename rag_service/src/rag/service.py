import logging
from src.core.config import settings

logger = logging.getLogger(__name__)


class RAGService:
    def __init__(self):
        self.pinecone_key = settings.pinecone_api_key
        self.openai_key = settings.openai_api_key

    async def generate_answer(self, query: str) -> str:
        logger.info(f"Querying vector database with: {query}")

        context = self._mock_vector_search(query)

        logger.info("Generating response with LLM")
        answer = self._mock_llm_generation(query, context)

        return answer

    def _mock_vector_search(self, query: str) -> str:
        if "salesforce" in query.lower():
            return "Salesforce limits API requests per 24-hour period."
        return "Generic documentation context."

    def _mock_llm_generation(self, query: str, context: str) -> str:
        return f"Based on knowledge ({context}), the answer to '{query}' is: Simulated AI response."
