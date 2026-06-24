# Diseño y Despliegue de Microservicios en Go

La empresa Pragma necesita implementar un sistema de microservicios para su plataforma de banca digital. Los servicios deben comunicarse a través de gRPC y ser desplegados en un entorno de Kubernetes utilizando Docker. El objetivo es crear un sistema robusto, escalable y de alto rendimiento que pueda manejar el procesamiento de transacciones financieras de manera eficiente.

## Informacion General

| Campo | Valor |
|-------|-------|
| **Tema** | Microservicios en Go |
| **Nivel** | advanced-l1 |
| **Tipo** | practical |
| **Tiempo estimado** | 20 horas |

## Fases del Reto

### Fase 0: Configuración del Proyecto

**Objetivo:** Obtener el proyecto base funcional enviando el Código Base a un asistente de IA, que lo analizará, corregirá errores y generará un ZIP listo para usar.

**Tiempo estimado:** 15-30 minutos

**Instrucciones:**

- Asegúrate de tener instalado para ejecutar el proyecto: Go 1.21+, VS Code o GoLand.
- Copia todo el contenido del campo **Código Base** de este reto — incluyendo el texto de instrucciones que aparece al inicio.
- Abre un asistente de IA (Claude en claude.ai, ChatGPT o Gemini — se recomienda Claude), pega el contenido copiado en el chat y envíalo.
- El asistente analizará los archivos, corregirá errores y generará un archivo ZIP descargable. Descárgalo y extráelo en la carpeta donde quieras trabajar.
- Ejecuta `go build ./...`. Si no hay errores, estás listo.

**Entregable:** El proyecto compila/arranca sin errores.

<details>
<summary>Pistas de conocimiento</summary>

- Copia el Código Base completo incluyendo el texto de instrucciones al inicio — esas instrucciones le indican al asistente exactamente qué hacer con los archivos.
- Si el asistente no genera el ZIP automáticamente al terminar el análisis, escríbele: "genera el ZIP ahora".
- Si el proyecto tiene errores al arrancar, comparte el mensaje de error con el mismo asistente para que lo corrija.

</details>

### Fase 1: Definición de Servicios

**Objetivo:** Identificar y definir los microservicios necesarios para el sistema de banca digital.

**Tiempo estimado:** 4 horas

**Instrucciones:**

- Enumera los microservicios requeridos para el sistema.
- Define las responsabilidades y dependencias de cada microservicio.
- Identifica las interacciones entre los microservicios.

**Entregable:** Documento que describe los microservicios, sus responsabilidades y dependencias.

<details>
<summary>Pistas de conocimiento</summary>

- Considera las operaciones financieras típicas y cómo pueden modularizarse en servicios independientes.
- Piensa en la comunicación entre servicios y cómo se pueden manejar las dependencias.

</details>

### Fase 2: Diseño de la Comunicación

**Objetivo:** Diseñar la comunicación entre los microservicios utilizando gRPC.

**Tiempo estimado:** 6 horas

**Instrucciones:**

- Define los mensajes y servicios gRPC necesarios para la comunicación entre microservicios.
- Especifica los métodos y parámetros para cada servicio.
- Considera la idempotencia y la tolerancia a fallos en la comunicación.

**Entregable:** Documento que describe los mensajes y servicios gRPC, incluyendo métodos y parámetros.

<details>
<summary>Pistas de conocimiento</summary>

- Revisa la documentación de gRPC para entender cómo definir servicios y mensajes.
- Considera cómo garantizar la idempotencia y la tolerancia a fallos en la comunicación.

</details>

### Fase 3: Despliegue en Kubernetes

**Objetivo:** Desplegar los microservicios en un entorno de Kubernetes utilizando Docker.

**Tiempo estimado:** 6 horas

**Instrucciones:**

- Crea los Dockerfiles necesarios para cada microservicio.
- Define los manifests de Kubernetes para desplegar los microservicios.
- Configura la comunicación entre los microservicios en el entorno de Kubernetes.

**Entregable:** Dockerfiles y manifests de Kubernetes para cada microservicio.

<details>
<summary>Pistas de conocimiento</summary>

- Revisa la documentación de Docker y Kubernetes para entender cómo crear Dockerfiles y manifests.
- Considera cómo configurar la red y el descubrimiento de servicios en Kubernetes.

</details>

### Fase 4: Optimización y Escalabilidad

**Objetivo:** Optimizar y escalar el sistema de microservicios para manejar altas cargas de trabajo.

**Tiempo estimado:** 4 horas

**Instrucciones:**

- Identifica los puntos de cuello de botella en el sistema.
- Propone soluciones para optimizar el rendimiento y la escalabilidad.
- Implementa las soluciones propuestas y mide el impacto en el rendimiento.

**Entregable:** Documento que describe las soluciones de optimización y escalabilidad implementadas, incluyendo métricas de rendimiento.

<details>
<summary>Pistas de conocimiento</summary>

- Utiliza herramientas de profiling y monitoring para identificar los puntos de cuello de botella.
- Considera técnicas de caché, particionamiento y paralelismo para optimizar el rendimiento.

</details>

## Dimensiones Evaluadas

- **queEs**: ¿Qué son los microservicios y por qué se utilizan en sistemas de banca digital?
- **paraQueSirve**: ¿Para qué sirve gRPC en la comunicación entre microservicios?
- **comoSeUsa**: ¿Cómo se utilizan Docker y Kubernetes para desplegar microservicios?
- **erroresComunes**: ¿Cuáles son los errores comunes en la implementación de microservicios y cómo se pueden evitar?
- **queDecisionesImplica**: ¿Qué decisiones implica el diseño y despliegue de microservicios en un entorno de producción?

## Criterios de Evaluacion

- Definición clara de los microservicios y sus responsabilidades.
- Diseño de la comunicación entre microservicios utilizando gRPC.
- Despliegue de los microservicios en un entorno de Kubernetes utilizando Docker.
- Implementación de soluciones de optimización y escalabilidad.

---

*Reto generado automaticamente por Challenge Generator - Pragma*
