# API de Clima por CEP

API REST em Go que recebe um CEP brasileiro, identifica a cidade via ViaCEP e retorna a temperatura atual em Celsius, Fahrenheit e Kelvin usando WeatherAPI.

## Endpoints

### `GET /weather/{cep}`

- **200** — Retorna temperaturas em JSON
- **422** — CEP inválido (`invalid zipcode`)
- **404** — CEP não encontrado (`can not find zipcode`)

Exemplo de resposta:

```json
{"temp_C": 28.5, "temp_F": 83.3, "temp_K": 301.5}
```

## Rodar localmente

```bash
docker build -t app .
docker run -p 8080:8080 -e WEATHER_API_KEY=sua_chave app
```

## Testes

```bash
go test ./...
```

## Deploy no Cloud Run

```bash
gcloud run deploy labs-go-cloud-run \
  --source . \
  --region southamerica-east1 \
  --set-env-vars WEATHER_API_KEY=sua_chave \
  --allow-unauthenticated
```

**URL em produção:** https://labs-go-cloud-run-35769264774.southamerica-east1.run.app

Exemplo:

```bash
curl https://labs-go-cloud-run-35769264774.southamerica-east1.run.app/weather/01001000
```
