//! Serves the preserved vanilla-JS application.
//!
//! Every file is embedded at build time from `public-demo-files.txt`, so the
//! served bytes are exactly the reviewed frontend tree and no request can reach
//! an arbitrary path on disk. Application pages require a live session; the
//! stylesheets and scripts stay public because the sign-in page needs them
//! before a session exists.

use axum::{
    extract::{Request, State},
    http::{StatusCode, header},
    response::{IntoResponse, Redirect, Response},
};

use crate::identity::Identity;

type PublicFile = (&'static str, &'static str, &'static [u8]);
const PUBLIC_FILES: &[PublicFile] = include!(concat!(env!("OUT_DIR"), "/frontend.rs"));

/// The application shell. Signing in lands here.
const APP_PAGE: &str = "/index.html";
/// The sign-in page, reachable without a session.
const SIGN_IN_PAGE: &str = "/live-login.html";
const SIGN_IN_PATH: &str = "/login";

/// `style-src-attr` is required because the preserved application composes
/// `style="…"` attributes while rendering (bar widths, heatmap cells). Inline
/// `<style>` blocks and inline scripts stay blocked, as does every remote
/// origin, so the original look is kept without weakening script execution.
const CONTENT_SECURITY_POLICY: &str = "default-src 'self'; base-uri 'none'; form-action 'self'; \
     object-src 'none'; frame-ancestors 'none'; img-src 'self' data:; \
     script-src 'self'; style-src 'self'; style-src-attr 'unsafe-inline'; \
     connect-src 'self'";

/// Pages are gated; assets are not, because the sign-in page loads them.
fn is_public(path: &str) -> bool {
    path.starts_with("/assets/") || path == SIGN_IN_PAGE
}

/// Maps a request path onto an embedded file. Only exact manifest entries are
/// accepted, so traversal, case tricks and unlisted files cannot resolve.
fn resolve(path: &str) -> Option<&'static str> {
    let candidate = match path {
        "/" => APP_PAGE,
        SIGN_IN_PATH => SIGN_IN_PAGE,
        other => other,
    };
    PUBLIC_FILES
        .iter()
        .find(|file| file.0 == candidate)
        .map(|file| file.0)
}

pub(crate) async fn serve(State(auth): State<Identity>, request: Request) -> Response {
    if request.method() != axum::http::Method::GET && request.method() != axum::http::Method::HEAD {
        return StatusCode::METHOD_NOT_ALLOWED.into_response();
    }
    let path = request.uri().path();
    let Some(file) = resolve(path) else {
        // An unknown path reveals nothing about which pages exist.
        return StatusCode::NOT_FOUND.into_response();
    };

    if !is_public(file) && !auth.signed_in(request.headers()).await {
        // 303 keeps the browser on a GET and carries no state in the URL.
        return Redirect::to(SIGN_IN_PATH).into_response();
    }
    // A signed-in visitor has no use for the sign-in form.
    if file == SIGN_IN_PAGE && auth.signed_in(request.headers()).await {
        return Redirect::to("/").into_response();
    }

    let Some((_, content_type, contents)) = PUBLIC_FILES.iter().find(|entry| entry.0 == file) else {
        return StatusCode::NOT_FOUND.into_response();
    };
    (
        [
            (header::CONTENT_TYPE, *content_type),
            (header::X_CONTENT_TYPE_OPTIONS, "nosniff"),
            (header::CACHE_CONTROL, "no-store"),
            (header::CONTENT_SECURITY_POLICY, CONTENT_SECURITY_POLICY),
            (header::REFERRER_POLICY, "no-referrer"),
            (header::X_FRAME_OPTIONS, "DENY"),
        ],
        *contents,
    )
        .into_response()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_manifest_carries_the_application_shell_and_sign_in_page() {
        for page in [APP_PAGE, SIGN_IN_PAGE, "/dashboard.html", "/my-workspace.html"] {
            assert!(resolve(page).is_some(), "{page} must be embedded");
        }
        assert_eq!(resolve("/"), Some(APP_PAGE));
        assert_eq!(resolve(SIGN_IN_PATH), Some(SIGN_IN_PAGE));
    }

    #[test]
    fn unlisted_and_traversing_paths_do_not_resolve() {
        for path in [
            "/../.env",
            "/assets/../../.env",
            "/Index.html",
            "/clearsight-v2-demo.html",
            "/screenshots/v2.7/01-reports-copilot.png",
        ] {
            assert!(resolve(path).is_none(), "{path} must not resolve");
        }
    }

    #[test]
    fn pages_are_gated_and_assets_are_not() {
        assert!(!is_public(APP_PAGE));
        assert!(!is_public("/dashboard.html"));
        assert!(is_public(SIGN_IN_PAGE));
        assert!(is_public("/assets/styles.css"));
        assert!(is_public("/assets/live-bootstrap.js"));
    }
}
