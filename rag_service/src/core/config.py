from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    pinecone_api_key: str = "mock_key"
    openai_api_key: str = "mock_key"

    class Config:
        env_file = ".env"


settings = Settings()
