FROM python:3.11-alpine

WORKDIR /opt/app

COPY requirements.txt .  

RUN pip install -r requirements.txt 

EXPOSE 8000

COPY . .


