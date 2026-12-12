FROM python:3.12-slim
WORKDIR /srv
COPY requirements.txt .
# Untuk metode "embedding": jalankan build dengan --build-arg WITH_EMBEDDING=1
ARG WITH_EMBEDDING=0
RUN pip install --no-cache-dir -r requirements.txt \
 && if [ "$WITH_EMBEDDING" = "1" ]; then pip install --no-cache-dir sentence-transformers==3.3.1; fi
COPY app ./app
EXPOSE 8000
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
