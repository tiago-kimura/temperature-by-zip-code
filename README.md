# Temperature by Zip Code API

This API provides the current temperature for a given Brazilian zip code (CEP). It integrates with ViaCEP for address lookup and WeatherAPI for temperature data.

## Features
- Get temperature in Celsius, Fahrenheit, and Kelvin by zip code
- Error handling for invalid or not found zip codes

## How to Run Locally

### Prerequisites
- Docker and Docker Compose installed
- Go 1.22+ (for local development)

### Environment Variables
- `WEATHERAPI_KEY`: Your WeatherAPI key (required)

### Using Docker Compose
```bash
# Set your WeatherAPI key in docker-compose.yml or as an environment variable
make run
```

### Using Go Directly
```bash
export WEATHERAPI_KEY=your_api_key
export PORT=8080
# Run the server
cd cmd/temperature
go run main.go
```

## Deploying to Google Cloud Run
1. Build and push your container image to Google Container Registry.
2. Deploy to Cloud Run.
3. Set the environment variable `WEATHERAPI_KEY` in the Cloud Run service settings.

## Example Request (Cloud Run)

```bash
curl --location 'https://temperature-by-zip-code-1011925338135.us-central1.run.app/temperature/09684010'
```

## Response Example
```json
{
  "temp_C": 22.5,
  "temp_F": 72.5,
  "temp_K": 295.5
}
```

## Error Responses
- Invalid zip code:
  ```json
  { "message": "invalid zipcode" }
  ```
- Zip code not found:
  ```json
  { "message": "can not find zipcode" }
  ```
- Weather API error:
  ```json
  { "message": "error querying weather: ..." }
  ```

## License
MIT
