FROM python:3.12-alpine

WORKDIR /app

COPY app/ .

RUN pip install --no-cache-dir flask requests

EXPOSE 5000

CMD ["python", "server.py"]
