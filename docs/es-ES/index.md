---
title: Pure ERP — documentación del MVP
layout: default
lang: es-ES
---

{% include docs-controls.html locale="es-ES" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Oscuro" %}

# Pure ERP

Esta documentación describe las funciones disponibles, dónde consultar el código y el trabajo que queda para el MVP. Las capturas muestran la aplicación con datos de ejemplo.

## Estado actual

- **Base y acceso:** Go, Connect, Protocol Buffers, Angular Material y CockroachDB con TLS. Inicio de sesión, selección de tienda después de validar la contraseña, nueva validación de la membresía, TOTP obligatorio para administradores y permisos comprobados por la API. Las nuevas contraseñas requieren al menos 12 caracteres. Las invitaciones y la recuperación de contraseña aún no están implementadas; SMTP será configurable.
- **Categorías y productos:** creación y edición de categorías; búsqueda, edición, activación y desactivación de productos. El precio de venta es obligatorio, incluso si es cero. Imágenes JPG, PNG y WebP de hasta 5 MB. Los cambios quedan registrados en auditoría.
- **Inventario:** saldo inicial, recepciones, ajustes por recuento físico, registro inmutable de movimientos, historial y conciliación. Para reducir existencias se necesita un administrador; se rechazan saldos negativos. Las claves de idempotencia protegen las escrituras.
- **Cajas:** el administrador registra los terminales físicos en Configuración. Administradores y vendedores consultan terminales activos y pueden abrir o cerrar una sesión; cada terminal admite una sola sesión abierta. Solo un administrador puede registrar directamente una entrada o retirada de efectivo. El vendedor puede solicitar una entrada o retirada de efectivo; un administrador la aprueba o rechaza. Una solicitud pendiente impide cerrar la caja.
- **Interfaz:** rutas `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` y `/cash`. La aplicación admite 25 idiomas: los 24 oficiales de la UE y portugués de Brasil. El tema sigue al sistema de forma predeterminada; también se puede elegir y guardar el modo claro u oscuro.

**Referencias al código:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Pantallas

{% include docs-screenshot.html locale="es-ES" screen="categories" alt="Categorías" light_label="Claro" dark_label="Oscuro" %}

{% include docs-screenshot.html locale="es-ES" screen="products" alt="Productos" light_label="Claro" dark_label="Oscuro" %}

{% include docs-screenshot.html locale="es-ES" screen="inventory" alt="Inventario" light_label="Claro" dark_label="Oscuro" %}

{% include docs-screenshot.html locale="es-ES" screen="cash-registers" alt="Terminales de caja" light_label="Claro" dark_label="Oscuro" %}

{% include docs-screenshot.html locale="es-ES" screen="cash-session" alt="Sesión de caja abierta" light_label="Claro" dark_label="Oscuro" %}

{% include docs-screenshot.html locale="es-ES" screen="sales" alt="Pantalla de ventas" light_label="Claro" dark_label="Oscuro" %}

La devolución puede ser parcial o total. Solo los artículos aprobados para la reventa vuelven al stock; el reembolso se limita a los pagos recibidos y requiere la aprobación de un administrador.

Las ventas se registran en una sesión de caja abierta. Los pagos se pueden dividir; el recibo no es un documento fiscal.

## Pruebas y límites

CI ejecuta pruebas Go, pruebas unitarias Angular y Playwright. Las pruebas de navegador usan una API simulada; no demuestran transacciones de CockroachDB ni una autorización fiscal real. Siguen pendientes las pruebas de ventas concurrentes, las comprobaciones adversariales del aislamiento entre tenants y un ejercicio de restauración de copias de seguridad. También falta medir automáticamente el contraste WCAG 2.2 AA.

Las ventas todavía no modifican el saldo de caja. El servicio impide cerrar cuando el contador de documentos fiscales sin resolver supera cero, pero el futuro flujo de ventas y documentos aún no actualiza ese contador. NFC-e en Brasil y el aviso para otros países están planificados, no implementados.

## Plan actual del MVP

1. Conectar ventas y estados fiscales con el saldo y el cierre de caja; las solicitudes y aprobaciones ya funcionan.
2. Crear ventas internas con carrito, precio recalculado en el servidor, pagos divididos, idempotencia y descuento atómico del inventario.
3. Las devoluciones están implementadas en la API y en `/sales`: se registran el motivo y las cantidades para reventa o descarte; solo un administrador aprueba reembolsos hasta el importe recibido.
4. Implementar NFC-e modelo 65 en Brasil: datos fiscales validados por el contable, certificado y CSC protegidos, generación y firma del XML, homologación en São Paulo, respuestas y rechazos de SEFAZ, conservación del XML/protocolo, DANFE con QR, cancelación y contingencia permitida por el estado.
5. En otros países, mostrar que la emisión fiscal está en desarrollo y mantenerla desactivada; evaluar las integraciones nacionales después del MVP.
6. Crear un catálogo público adaptable y una cola interna para solicitudes de reposición.
7. Añadir panel, informes de ventas/caja/inventario, importación y exportación CSV, invitaciones y recuperación de contraseña mediante SMTP configurable.
8. Antes del lanzamiento, probar concurrencia y aislamiento, revisar traducciones y accesibilidad, demostrar copia/restauración y validar privacidad y procedimientos fiscales brasileños.

[Idiomas oficiales de la UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Código fuente](https://github.com/PuraFome/Pure-ERP) · [Documentación principal en portugués de Brasil]({{ '/' | relative_url }})


