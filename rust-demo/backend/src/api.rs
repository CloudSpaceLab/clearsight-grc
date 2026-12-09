use std::time::Instant;

use axum::{
    Json, Router,
    extract::{FromRequest, Request},
    http::{HeaderValue, StatusCode, header},
    middleware::{self, Next},
    response::{IntoResponse, Response},
    routing::{any, get},
};
use serde::{Serialize, de::DeserializeOwned};
use uuid::Uuid;

#[derive(Clone, Copy)]
pub(crate) struct TraceId(Uuid);

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct Problem {
    r#type: &'static str,
    title: &'static str,
    status: u16,
    code: &'static str,
    trace_id: Uuid,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    errors: Vec<FieldIssue>,
}

#[derive(Serialize)]
pub struct FieldIssue {
    pub pointer: &'static str,
    pub code: &'static str,
    pub message: &'static str,
}

pub struct ApiError {
    trace_id: TraceId,
    status: StatusCode,
    code: &'static str,
    title: &'static str,
    errors: Vec<FieldIssue>,
}

impl ApiError {
    pub(crate) fn new(
        trace_id: TraceId,
        status: StatusCode,
        code: &'static str,
        title: &'static str,
    ) -> Self {
        Self {
            trace_id,
            status,
            code,
            title,
            errors: Vec::new(),
        }
    }
}

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        let problem = Problem {
            r#type: "about:blank",
            title: self.title,
            status: self.status.as_u16(),
            code: self.code,
            trace_id: self.trace_id.0,
            errors: self.errors,
        };
        (
            self.status,
            [(header::CONTENT_TYPE, "application/problem+json")],
            Json(problem),
        )
            .into_response()
    }
}

pub trait Validate {
    fn validate(&self) -> Result<(), Vec<FieldIssue>>;
}

/// Use with closed DTOs (serde deny_unknown_fields). The Axum JSON extractor
/// enforces its configured body limit and decoding before semantic validation.
pub struct ValidatedJson<T>(pub T);

impl<S, T> FromRequest<S> for ValidatedJson<T>
where
    S: Send + Sync,
    T: DeserializeOwned + Validate + Send,
{
    type Rejection = ApiError;

    async fn from_request(req: Request, state: &S) -> Result<Self, Self::Rejection> {
        let trace_id = req
            .extensions()
            .get::<TraceId>()
            .copied()
            .unwrap_or_else(new_trace);
        let Json(value) = Json::<T>::from_request(req, state)
            .await
            .map_err(|error| {
                let (status, code, title) = match error.status() {
                    StatusCode::UNSUPPORTED_MEDIA_TYPE => (
                        StatusCode::UNSUPPORTED_MEDIA_TYPE,
                        "media_type_unsupported",
                        "Unsupported Media Type",
                    ),
                    StatusCode::PAYLOAD_TOO_LARGE => (
                        StatusCode::PAYLOAD_TOO_LARGE,
                        "request_too_large",
                        "Payload Too Large",
                    ),
                    _ => (StatusCode::BAD_REQUEST, "invalid_request", "Bad Request"),
                };
                ApiError::new(trace_id, status, code, title)
            })?;
        value.validate().map_err(|errors| {
            let mut error = ApiError::new(
                trace_id,
                StatusCode::UNPROCESSABLE_ENTITY,
                "validation_failed",
                "Unprocessable Entity",
            );
            error.errors = errors;
            error
        })?;
        Ok(Self(value))
    }
}

fn new_trace() -> TraceId {
    TraceId(Uuid::new_v4())
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct ApiInfo {
    api_version: &'static str,
    open_api_url: &'static str,
}

async fn info() -> Json<ApiInfo> {
    Json(ApiInfo {
        api_version: "v1",
        open_api_url: "/api/v1/openapi.yaml",
    })
}

async fn openapi() -> impl IntoResponse {
    (
        [(header::CONTENT_TYPE, "application/yaml")],
        include_str!("../openapi.foundation.yaml"),
    )
}

async fn not_found(axum::Extension(trace_id): axum::Extension<TraceId>) -> ApiError {
    ApiError::new(
        trace_id,
        StatusCode::NOT_FOUND,
        "source_unavailable",
        "Not Found",
    )
}

async fn request_context(mut request: Request, next: Next) -> Response {
    let trace = new_trace();
    let started_at = Instant::now();
    let method = request.method().clone();
    request.extensions_mut().insert(trace);
    let mut response = next.run(request).await;
    let status = response.status();
    response.headers_mut().insert(
        "x-request-id",
        HeaderValue::from_str(&trace.0.to_string()).expect("UUID is a valid header value"),
    );
    response.headers_mut().insert(
        header::CACHE_CONTROL,
        HeaderValue::from_static("no-store"),
    );
    tracing::info!(
        trace_id = %trace.0,
        %method,
        status = status.as_u16(),
        elapsed_ms = started_at.elapsed().as_millis() as u64,
        "API request"
    );
    response
}

pub(crate) fn router(identity: crate::identity::Identity) -> Router {
    Router::new()
        .merge(crate::identity::router(identity.clone()))
        .merge(crate::workspace::router(identity))
        .route("/api/v1", get(info))
        .route("/api/v1/", get(info))
        .route("/api/v1/openapi.yaml", get(openapi))
        .route("/api/v1/{*path}", any(not_found))
        .method_not_allowed_fallback(
            |axum::Extension(trace): axum::Extension<TraceId>| async move {
                ApiError::new(
                    trace,
                    StatusCode::METHOD_NOT_ALLOWED,
                    "method_not_allowed",
                    "Method Not Allowed",
                )
            },
        )
        .layer(middleware::from_fn(request_context))
}

#[cfg(test)]
mod tests {
    use axum::{
        body::{Body, to_bytes},
        http::Request,
    };
    use serde::Deserialize;
    use tower::ServiceExt;

    use super::*;

    #[derive(Deserialize)]
    #[serde(deny_unknown_fields)]
    struct TestRequest {
        label: String,
    }

    impl Validate for TestRequest {
        fn validate(&self) -> Result<(), Vec<FieldIssue>> {
            if self.label.trim().is_empty() {
                return Err(vec![FieldIssue {
                    pointer: "/label",
                    code: "required",
                    message: "Enter a label",
                }]);
            }
            Ok(())
        }
    }

    #[tokio::test]
    async fn validation_rejects_unsafe_or_invalid_requests() {
        let app = Router::new()
            .route(
                "/",
                axum::routing::post(|ValidatedJson(_): ValidatedJson<TestRequest>| async {
                    StatusCode::NO_CONTENT
                }),
            )
            .layer(middleware::from_fn(request_context));

        for (body, media, expected) in [
            (r#"{"label":"ok"}"#, "application/json", 204),
            (r#"{"label":" "}"#, "application/json", 422),
            (r#"{"label":"ok","extra":true}"#, "application/json", 400),
            ("{", "application/json", 400),
            ("{}", "text/plain", 415),
        ] {
            let response = app
                .clone()
                .oneshot(
                    Request::post("/")
                        .header(header::CONTENT_TYPE, media)
                        .body(Body::from(body))
                        .unwrap(),
                )
                .await
                .unwrap();
            assert_eq!(response.status().as_u16(), expected);
            if expected != 204 {
                let trace = response.headers()["x-request-id"]
                    .to_str()
                    .unwrap()
                    .to_owned();
                assert_eq!(
                    response.headers()[header::CONTENT_TYPE],
                    "application/problem+json"
                );
                let bytes = to_bytes(response.into_body(), 4096).await.unwrap();
                let problem: serde_json::Value = serde_json::from_slice(&bytes).unwrap();
                assert_eq!(problem["traceId"].as_str(), Some(trace.as_str()));
                assert_eq!(problem["status"].as_u64(), Some(u64::from(expected)));
                if expected == 422 {
                    assert_eq!(problem["errors"][0]["pointer"], "/label");
                }
            }
        }
    }
}
