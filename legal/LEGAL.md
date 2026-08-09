# LEGAL.md — Social Meet (Proyecto B)

> **Versión**: 1.0 (borrador — necesita opinion legal formal)
> **Fecha**: 2026-07-27
> **Proyecto**: App de citas con Cita Segura

---

## 1. Marco Regulatorio Aplicable — Perú

### 1.1 Entidades Reguladoras

| Entidad | Jurisdicción | Tema |
|---------|-------------|------|
| **SBS** | Finanzas | Si hay manejo de fondos (suscripciones) |
| **INDECOPI** | Competencia, consumo | Derechos del consumidor |
| **MP** | Fiscalía | Cooperación con autoridades, denuncias |
| **SUNAT** | Tributaria | Ingresos por suscripciones |
| **MEF** | Economía | Política de infancia/adolescencia |
| **MIMP** | Mujer y Poblaciones Vulnerables | Protección de menores |

### 1.2 Leyes Aplicables

| Ley | Tema |
|-----|------|
| Ley 29733 (Protección de Datos Personales) | Datos personales, KYC, tracking |
| Ley 29571 (Código de Protección y Defensa del Consumidor) | Derechos del consumidor |
| Código Civil Peruano | Contratos, mayoría de edad (18) |
| Ley 30077 (Ley contra la Criminalidad Organizada) | Extorsión, amenazas |
| DL 1417 (Sistema de Protección de Niños, Niñas y Adolescentes) | Protección de menores |
| Reglamento de Ley 29733 | Detalles de protección de datos |

---

## 2. Cita Segura — Marco Legal del Tracking

### 2.1 GPS Tracking — ¿Legal?

```
PREGUNTA: ¿Podemos trackear ubicación GPS de usuarios durante una cita?

MARCO LEGAL:
→ Ley 29733: datos de ubicación = "datos personales"
→ Requieren consentimiento informado y específico
→ Solo pueden usarse para el fin declarado

NUESTRO MODELO:
→ El usuario ACEPTA voluntariamente al activar Cita Segura
→ El fin es声明ado: seguridad durante la cita
→ Los datos se usan SOLO si hay incidente o denuncia

CONCLUSION: ✅ Legal CON consentimiento explícito.
```

### 2.2 Cláusula Legal Obligatoria en T&C

```
TEXTO SUGERIDO:

"Al activar Cita Segura, el Usuario:

(a) Acepta que la Aplicación recolectará su ubicación GPS 
    en tiempo real desde la confirmación de la cita hasta 
    su finalización (máximo 4 horas);

(b) Entiende que sus datos (ubicación GPS, IP, número de 
    teléfono, fecha y hora de la cita) serán almacenados 
    de forma segura y podrán ser compartidos con autoridades 
    competentes del Perú únicamente en los siguientes casos:
    (i) ante una orden judicial válida;
    (ii) en caso de emergencia donde exista riesgo para 
         la vida o integridad física de cualquier persona;
    (iii) para cooperar con una investigación penal en curso;

(c) Entiende que tiene derecho a revocar este consentimiento 
    en cualquier momento, pero que la revocación no affectará 
    datos ya compartidos con autoridades en virtud de una 
    orden judicial válida;

(d) Entiende que la Aplicación NO comparte sus datos con 
    terceros con fines comerciales ni de marketing."

→ Requerir CHECKBOX explícito (no aceptado por defecto)
```

### 2.3 Retención de Datos

```
PERÍODOS DE RETENCIÓN:

→ Durante la cita: datos en vivo, accesibles solo para sistema
→ Post-cita sin incidentes: RETENER 30 DÍAS
→ Luego de 30 días sin denuncia: ANONIMIZAR
→ Con incidente/denuncia: RETENER hasta resolución del caso
→ Con orden judicial: ENTREGA a autoridades

JUSTIFICACIÓN:
→ 30 días = tiempo razonable para reportar incidente
→ Anonimizar = ya no es dato personal (Ley 29733)
→ Retener si hay caso = para cooperate con autoridades
```

---

## 3. KYC / Verificación de Identidad

### 3.1 Marco Legal

```
MODELO SIMILAR A UBER/DATING APPS:

→ KYC a través de proveedor externo (Onfido/Veriff)
→ Solo almacenamos HASH de verificación
→ Procesamos y descartamos — no somos base de datos de documentos
→ Consentimiento informado en T&C

CONSIDERACIONES ESPECIALES:
→ El usuario está proporcionando datos sensibles (selfie + documento)
→ Necesitamos explicar claramente: para qué, cuánto tiempo, qué pasa
→ Derecho de acceso y rectificación (art. 21, Ley 29733)
→ Derecho de cancelación (art. 26, Ley 29733)
```

### 3.2 Menores de Edad — Restricción Obligatoria

```
DECISIÓN: 18+ obligatorio, sin excepciones.

CÓDIGO CIVIL:
→ Menor de 18 años = menor de edad
→ No pueden consentir válidamente una cita con un adulto
→ Si hay un incidente con un menor → la plataforma ES responsable

OPCIONES PARA MENORES (si queremos captarlos):

1. "AMIGOS PRIMERO" (16-17):
   → Modo AMISTAD (no citas)
   → Solo quedadas grupales (mínimo 4 personas)
   → No pueden ver perfiles de +18
   → Adultos NO ven perfiles de 16-17
   → Padre/tutor debe aceptar T&C
   → REQUIERE opinión legal específica

2. ABSOLUTO BLOQUEO (recomendado):
   → 18+ only
   → Sin bypass posible
   → Más simple legalmente

RECOMENDACIÓN: 18+ universal. Explorar "Amigos Primero" en fase 2.
```

---

## 4. Sistema de Chat — Marco Legal

### 4.1 Chat con Expiración por Inactividad

```
PREGUNTA: ¿Es legal cerrar un chat por inactividad?

ANÁLISIS:
→ Sí. Es una condición del servicio que el usuario acepta.
→ No hay obligación de mantener un canal abierto infinitamente.
→ Es similar a lo que hacen los bancos con cuentas inactivas.

BASE LEGAL:
→ Las apps de mensajería tienen T&C que incluyen términos de uso
→ Si el usuario no responde, el servicio puede cerrar el canal
→ No hay ley que obligue a mantener chats abiertos

CONCLUSION: ✅ Legal. debe estar en T&C aceptados.
```

### 4.2 Contenido de Mensajes — Moderación

```
NUESTRA RESPONSABILIDAD:

→ No somos responsables del contenido de los mensajes (como Telegram)
→ Pero tenemos obligación de MODERAR si hay reportes

MODELO:
→ IA escanea mensajes en busca de palabras clave (armas, drogas, menores)
→ Si detecta → alerta a moderador humano
→ Moderador decide: eliminar contenido + warn al usuario
→ Si es grave → ban + reporte a autoridades

BASE LEGAL:
→ Ley 29733: no podemos leer mensajes (son datos personales)
→ Pero podemos ESCANEAR con IA si hay reporte de un usuario
→ Es un balance entre seguridad y privacidad

NOTA: Necesitamos opinion legal sobre el escaneo proactivo de mensajes.
```

---

## 5. Reporting a Autoridades

### 5.1 Cuándo debemos reportar

```
OBLIGACIONES LEGALES:

1. DENUNCIA DE OFICIO (art. 308 Código Procesal Penal):
   → Si sabemos de un crimen → debemos denunciar
   → No necesitamos que la víctima denuncie
   → Plazo: "tan pronto como tenga conocimiento"

2. REPORTE A UIF (lavado de activos):
   → Si hay sospecha de lavado → reportar a UIF-Perú
   → No necesitamos orden judicial
   → Plazo: 24 horas

3. PROTECCIÓN DE MENORES:
   → Si hay sospecha de menor involucrado → reportar al MIMP
   →即使 el menor dice que no quiere → debemos reportar

EN NUESTRO CONTEXTO:
→ Si botón pánico se activa + hay amenaza → debemos reportar
→ Si chat menciona explotación de menor → debemos reportar
→ Si hay evidencia de extorsión → debemos reportar
```

### 5.2 Cómo reportar

```
PROCESO:

1. RECOLECTAR EVIDENCIAS:
   → Mensajes (si están en nuestros servers)
   → IP + timestamp
   → Datos KYC del usuario
   → Ubicación GPS si aplica

2. SOLICITUD DE ORDEN (si es necesario):
   → Derivar a la víctima a la comisaría o fiscalía
   → Nosotros podemos entregar datos si hay orden judicial
   → Fuera del Perú: MLAT

3. CASO DE EMERGENCIA:
   → Si hay amenaza credible de daño físico inmediato
   → Compartir ubicación con policía/emergencias SIN orden
   → Documentar por qué fue necesario
```

---

## 6. Modelo de Citas — Aspectos Legales

### 6.1 ¿Somos responsables si hay un incidente en una cita?

```
ANÁLISIS:

→ Somos una PLATAFORMA, no el organizador de la cita
→ Los usuarios se encuentran voluntariamente
→ No hay supervisión física de las citas

SIN EMBARGO:
→ Si NO hicimos KYC → podríamos ser más responsables
→ Si la plataforma es percibida como "segura" → expectativa de responsabilidad

NUESTRO BLINDAJE:
→ T&C claros: "La plataforma no es responsable de lo que sucede en citas"
→ Cita Segura es un servicio OPTIONAL de seguridad
→ El usuario asume el riesgo de encontrarse
→ PERO: si ofrecemos Cita Segura y no funciona → problema

CONCLUSION: ✅ Con T&C adecuados + Cita Segura bien implementada = cubiertos.
```

### 6.2 Extorsión / Fraude dentro de la App

```
ESCENARIO: Un usuario extorsiona a otro dentro de la app.

NUESTRAS OBLIGACIONES:
1. Recibir el reporte de la víctima
2. предостав datos del extorsionador (si hay orden judicial)
3. Bloquear la cuenta del extorsionador
4. Reportar a policía si hay证据de crimen

CÓMO MANEJAMOS:
→ Botón de reporte en cada chat
→ Moderador humano revisa <4h
→ Si hay evidencia → ban + datos para autoridades
→ Si hay emergencia → compartilhar ubicación con emergencias
```

---

## 7. Open Legal Questions

- [ ] ¿El escaneo proactivo de mensajes con IA es legal bajo Ley 29733?
- [ ] ¿Necesitamos register como "plataforma digital" en INDECOPI?
- [ ] ¿El modelo de Cita Segura requiere autorización del MINTEL?
- [ ] ¿Qué pasa si un predator sexual usa la app con identidad falsa?
- [ ] ¿La geolocalización continua viola la privacidad bajo Ley 29733?

---

## 8. Próximos Pasos Legales

1. **Opinion legal formal**: Abogado especializado en protección de datos + apps
2. **T&C completos**: Con cláusulas de Cita Segura, moderación, reporting
3. **Política de privacidad**: GDPR + Ley 29733 compliant
4. **Protocolo de moderación**: Qué escaneamos, qué hacemos con resultados
5. **Convenio con policía**: Explorar si podemos tener canal directo con啥的

---

## 9. Referencia: Modelo Uber PSRT

```
UBER LEGAL PERÚ (fuente: uber.com/legal, actualizado 10/10/2025):

→ PSRT team 24/7 para solicitudes de emergencia
→ Portal dedicado: lert.uber.com
→ Requieren orden judicial para disclosure fuera de EE.UU. (via MLAT)
→ Pueden compartir ubicación en tiempo real CON consentimiento del usuario
→ En emergencia: pueden compartir sin consentimiento
→ NO permiten acceso en tiempo real e ininterrumpido a datos por autoridades

NUESTRO MODELO CITA SEGURA SIGUE ESTE BLUEPRINT.
```

---

*Este documento es un análisis preliminar, NO constituye consejo legal. Se requiere opinión legal formal.*
