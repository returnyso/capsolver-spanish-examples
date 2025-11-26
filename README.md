# CapSolver Demos

[![Python](https://img.shields.io/badge/Python-3.7+-blue.svg)](https://www.python.org/)
[![Node.js](https://img.shields.io/badge/Node.js-18+-green.svg)](https://nodejs.org/)
[![Rust](https://img.shields.io/badge/Rust-1.70+-orange.svg)](https://www.rust-lang.org/)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://go.dev/)
[![CapSolver](https://img.shields.io/badge/CapSolver-API-orange.svg)](https://www.capsolver.com/?utm_source=github_demos_capsolver&utm_medium=repo&utm_campaign=scraping)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Una coleccion de proyectos de demostracion que muestran como usar la API de [CapSolver](https://www.capsolver.com/?utm_source=github_demos_capsolver&utm_medium=repo&utm_campaign=scraping) para resolver varios tipos de captchas. Estos ejemplos te ayudan a integrar rapidamente la resolucion de captchas en tus proyectos de automatizacion.

## Que Incluye

Ejemplos de codigo listos para usar en **Python**, **Node.js**, **Rust** y **Go** para:

- ReCaptcha V2, V3 (incluyendo variantes Invisible y Enterprise)
- Cloudflare Turnstile y Challenge
- AWS WAF Captcha
- Geetest V3 y V4
- DataDome
- MtCaptcha
- Reconocimiento de Imagenes (OCR, Clasificacion, Slider/Rotate)

## Inicio Rapido

### 1. Obtener tu Clave API

Registrate en el [Panel de CapSolver](https://dashboard.capsolver.com/?utm_source=github_demos_capsolver&utm_medium=repo&utm_campaign=scraping) y obtiene tu clave API.

### 2. Elige tu lenguaje

**Python:**
```bash
cd python/recaptchav2
pip install -r requirements.txt
```

**Node.js:**
```bash
cd nodejs/recaptchav2
npm install
```

**Rust:**
```bash
cd rust/recaptchav2
# Las dependencias son gestionadas por Cargo
```

**Go:**
```bash
cd go/recaptchav2
# No se necesitan dependencias externas
```

### 3. Agrega tu clave API

Edita el archivo `.env` en cualquier carpeta de demo:
```
CAPSOLVER_API_KEY=tu_clave_api_aqui
```

### 4. Ejecutar

```bash
# Python
python main.py

# Node.js
node main.js

# Rust
cargo run --bin main

# Go
go run main.go
```

## Demos Disponibles

### ReCaptcha
| Tipo de Captcha | Python | Node.js | Rust | Go |
|-----------------|--------|---------|------|-----|
| ReCaptcha V2 | [main.py](python/recaptchav2/main.py) | [main.js](nodejs/recaptchav2/main.js) | [main.rs](rust/recaptchav2/src/main.rs) | [main.go](go/recaptchav2/main.go) |
| ReCaptcha V2 Invisible | [recaptchav2_invisible.py](python/recaptchav2/recaptchav2_invisible.py) | [recaptchav2_invisible.js](nodejs/recaptchav2/recaptchav2_invisible.js) | [recaptchav2_invisible.rs](rust/recaptchav2/src/recaptchav2_invisible.rs) | [recaptchav2_invisible.go](go/recaptchav2/recaptchav2_invisible.go) |
| ReCaptcha V2 Enterprise | [recaptchav2_enterprise.py](python/recaptchav2/recaptchav2_enterprise.py) | [recaptchav2_enterprise.js](nodejs/recaptchav2/recaptchav2_enterprise.js) | [recaptchav2_enterprise.rs](rust/recaptchav2/src/recaptchav2_enterprise.rs) | [recaptchav2_enterprise.go](go/recaptchav2/recaptchav2_enterprise.go) |
| ReCaptcha V3 | [main.py](python/recaptchav3/main.py) | [main.js](nodejs/recaptchav3/main.js) | [main.rs](rust/recaptchav3/src/main.rs) | [main.go](go/recaptchav3/main.go) |
| ReCaptcha V3 Enterprise | [recaptchav3_enterprise.py](python/recaptchav3/recaptchav3_enterprise.py) | [recaptchav3_enterprise.js](nodejs/recaptchav3/recaptchav3_enterprise.js) | [recaptchav3_enterprise.rs](rust/recaptchav3/src/recaptchav3_enterprise.rs) | [recaptchav3_enterprise.go](go/recaptchav3/recaptchav3_enterprise.go) |

### Otros Captchas
| Tipo de Captcha | Python | Node.js | Rust | Go | Proxy Requerido |
|-----------------|--------|---------|------|-----|-----------------|
| Geetest V3 | [geetest_v3.py](python/geetest/geetest_v3.py) | [geetest_v3.js](nodejs/geetest/geetest_v3.js) | [geetest_v3.rs](rust/geetest/src/geetest_v3.rs) | [geetest_v3.go](go/geetest/geetest_v3.go) | No |
| Geetest V4 | [geetest_v4.py](python/geetest/geetest_v4.py) | [geetest_v4.js](nodejs/geetest/geetest_v4.js) | [geetest_v4.rs](rust/geetest/src/geetest_v4.rs) | [geetest_v4.go](go/geetest/geetest_v4.go) | No |
| MtCaptcha | [main.py](python/mtcaptcha/main.py) | [main.js](nodejs/mtcaptcha/main.js) | [main.rs](rust/mtcaptcha/src/main.rs) | [main.go](go/mtcaptcha/main.go) | No |
| AWS WAF | [main.py](python/awswaf/main.py) | [main.js](nodejs/awswaf/main.js) | [main.rs](rust/awswaf/src/main.rs) | [main.go](go/awswaf/main.go) | No |
| DataDome | [main.py](python/datadome/main.py) | [main.js](nodejs/datadome/main.js) | [main.rs](rust/datadome/src/main.rs) | [main.go](go/datadome/main.go) | **Si** |
| Cloudflare Turnstile | [main.py](python/cloudflare_turnstile/main.py) | [main.js](nodejs/cloudflare_turnstile/main.js) | [main.rs](rust/cloudflare_turnstile/src/main.rs) | [main.go](go/cloudflare_turnstile/main.go) | No |
| Cloudflare Challenge | [main.py](python/cloudflare_challenge/main.py) | [main.js](nodejs/cloudflare_challenge/main.js) | [main.rs](rust/cloudflare_challenge/src/main.rs) | [main.go](go/cloudflare_challenge/main.go) | **Si** |

### Reconocimiento de Imagenes (Respuesta Sincrona)
| Tipo de Tarea | Python | Node.js | Rust | Go |
|---------------|--------|---------|------|-----|
| ImageToText (OCR) | [image_to_text.py](python/image_recognition/image_to_text.py) | [image_to_text.js](nodejs/image_recognition/image_to_text.js) | [image_to_text.rs](rust/image_recognition/src/image_to_text.rs) | [image_to_text.go](go/image_recognition/image_to_text.go) |
| Clasificacion ReCaptcha | [recaptcha_classification.py](python/image_recognition/recaptcha_classification.py) | [recaptcha_classification.js](nodejs/image_recognition/recaptcha_classification.js) | [recaptcha_classification.rs](rust/image_recognition/src/recaptcha_classification.rs) | [recaptcha_classification.go](go/image_recognition/recaptcha_classification.go) |
| Clasificacion AWS WAF | [awswaf_classification.py](python/image_recognition/awswaf_classification.py) | [awswaf_classification.js](nodejs/image_recognition/awswaf_classification.js) | [awswaf_classification.rs](rust/image_recognition/src/awswaf_classification.rs) | [awswaf_classification.go](go/image_recognition/awswaf_classification.go) |
| Vision Engine (Slider/Rotate) | [vision_engine.py](python/image_recognition/vision_engine.py) | [vision_engine.js](nodejs/image_recognition/vision_engine.js) | [vision_engine.rs](rust/image_recognition/src/vision_engine.rs) | [vision_engine.go](go/image_recognition/vision_engine.go) |

## Notas

- **Proxy requerido**: DataDome y Cloudflare Challenge necesitan tu propio proxy. Agregalo al `.env`:
  ```
  PROXY=ip:puerto:usuario:contraseña
  ```
- **Las tareas de Reconocimiento de Imagenes** devuelven resultados inmediatamente (no se necesita polling)
- Consulta la [Documentacion de CapSolver](https://docs.capsolver.com/?utm_source=github_demos_capsolver&utm_medium=repo&utm_campaign=scraping) para la referencia completa de la API

## Contribuir

¿Encontraste un error o quieres agregar un nuevo ejemplo? ¡Los PRs son bienvenidos!

## Licencia

MIT
