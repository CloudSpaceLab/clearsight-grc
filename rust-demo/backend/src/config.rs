use std::{
    env,
    net::{IpAddr, SocketAddr},
};

use url::Url;

#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Environment {
    Development,
    Test,
    HostedDemo,
}

pub struct Config {
    environment: Environment,
    pub(crate) origin: String,
    pub(crate) bind: SocketAddr,
    pub(crate) database_url: String,
    pub(crate) database_name: String,
    pub(crate) database_username: String,
}

impl Config {
    pub fn from_env() -> Result<Self, &'static str> {
        let app_env = env::var("APP_ENV").unwrap_or_else(|_| "development".to_owned());
        let environment = match app_env.as_str() {
            "development" => Environment::Development,
            "test" => Environment::Test,
            "hosted-demo" => Environment::HostedDemo,
            _ => return Err("APP_ENV must be development, test, or hosted-demo"),
        };

        let host: IpAddr = env::var("APP_HOST")
            .unwrap_or_else(|_| "127.0.0.1".to_owned())
            .parse()
            .map_err(|_| "APP_HOST must be an IP address")?;
        let port: u16 = env::var("APP_PORT")
            .unwrap_or_else(|_| "8080".to_owned())
            .parse()
            .map_err(|_| "APP_PORT must be a valid TCP port")?;
        if port == 0 {
            return Err("APP_PORT must be nonzero");
        }

        let database_url = required("DATABASE_URL")?;
        let database_name = required("DB_DATABASE")?;
        let database_username = required("DB_USERNAME")?;
        validate_database_url(&database_url, &database_name, &database_username)?;
        validate_environment_target(
            environment,
            &database_url,
            &database_name,
            &database_username,
        )?;

        let raw_origin = env::var("APP_ORIGIN").unwrap_or_else(|_| format!("http://127.0.0.1:{port}"));
        let origin = validate_origin(environment, &raw_origin)?;

        Ok(Self {
            environment,
            origin,
            bind: SocketAddr::new(host, port),
            database_url,
            database_name,
            database_username,
        })
    }

    pub fn environment(&self) -> Environment {
        self.environment
    }

    pub fn bind_address(&self) -> SocketAddr {
        self.bind
    }

    pub fn validate_server_account(&self) -> Result<(), &'static str> {
        if self.environment == Environment::HostedDemo && self.database_username != "clearsight_demo_app" {
            return Err("The hosted demo server requires the runtime MySQL account");
        }
        Ok(())
    }
}

fn validate_origin(environment: Environment, raw: &str) -> Result<String, &'static str> {
    let url = Url::parse(raw).map_err(|_| "Invalid APP_ORIGIN")?;
    let origin = url.origin().ascii_serialization();
    let local_http = environment != Environment::HostedDemo
        && url.scheme() == "http"
        && matches!(url.host_str(), Some("127.0.0.1" | "localhost" | "[::1]"));
    if raw.trim_end_matches('/') != origin || (url.scheme() != "https" && !local_http) {
        return Err("APP_ORIGIN must be an HTTPS origin, or loopback HTTP for local development and tests");
    }
    Ok(origin)
}

fn required(key: &'static str) -> Result<String, &'static str> {
    match env::var(key) {
        Ok(value) if !value.is_empty() => Ok(value),
        _ => Err(key),
    }
}

fn validate_database_url(url: &str, database: &str, username: &str) -> Result<(), &'static str> {
    let parsed = Url::parse(url).map_err(|_| "DATABASE_URL must be a valid MySQL URL")?;
    if parsed.scheme() != "mysql" || parsed.host_str().is_none() {
        return Err("DATABASE_URL must select MySQL and a database host");
    }
    if username.eq_ignore_ascii_case("root") || parsed.username() != username {
        return Err("DATABASE_URL must use the dedicated non-root DB_USERNAME");
    }
    if parsed.path().strip_prefix('/') != Some(database) || parsed.fragment().is_some() {
        return Err("DATABASE_URL must select DB_DATABASE without a fragment");
    }
    if parsed.password().is_none_or(str::is_empty) {
        return Err("DATABASE_URL must supply an application password");
    }
    Ok(())
}

fn validate_environment_target(
    environment: Environment,
    url: &str,
    schema: &str,
    account: &str,
) -> Result<(), &'static str> {
    let parsed = Url::parse(url).map_err(|_| "Invalid DATABASE_URL")?;
    let test_target = parsed.host_str() == Some("mysql-test")
        && parsed.port() == Some(3306)
        && schema == "clearsight_test"
        && account == "clearsight_test_app";
    let hosted_target = schema == "clearsight_demo"
        && matches!(account, "clearsight_demo_app" | "clearsight_demo_migrate")
        && parsed.host_str() == Some("mysql")
        && parsed.port() == Some(3306);
    match environment {
        Environment::Test if test_target && parsed.query().is_none() => Ok(()),
        Environment::HostedDemo if hosted_target && parsed.query().is_none() => Ok(()),
        Environment::Development
            if !matches!(schema, "clearsight_test" | "clearsight_demo")
                && !matches!(account, "clearsight_test_app" | "clearsight_demo_app" | "clearsight_demo_migrate")
                && parsed.host_str() != Some("mysql-test") => Ok(()),
        _ => Err("The configured MySQL target does not match APP_ENV"),
    }
}

#[cfg(test)]
mod tests {
    use super::{Environment, validate_database_url, validate_environment_target, validate_origin};

    #[test]
    fn hosted_demo_requires_https_and_its_dedicated_mysql_target() {
        let staging = "https://localhost:14443";
        assert_eq!(validate_origin(Environment::HostedDemo, staging).as_deref(), Ok(staging));
        assert!(validate_origin(Environment::HostedDemo, "http://localhost:14443").is_err());
        let account = "clearsight_demo_app";
        let schema = "clearsight_demo";
        let target = "mysql://clearsight_demo_app:example@mysql:3306/clearsight_demo";
        assert!(validate_environment_target(Environment::HostedDemo, target, schema, account).is_ok());
        assert!(validate_environment_target(Environment::Development, target, schema, account).is_err());
        assert!(validate_environment_target(Environment::HostedDemo, target, "clearsight_dev", account).is_err());
    }

    #[test]
    fn only_compose_test_target_is_accepted_for_testing() {
        let schema = "clearsight_test";
        let account = "clearsight_test_app";
        let isolated = "mysql://clearsight_test_app:secret@mysql-test:3306/clearsight_test";
        assert!(validate_environment_target(Environment::Test, isolated, schema, account).is_ok());
        assert!(validate_environment_target(Environment::Development, isolated, schema, account).is_err());
        let other_host = isolated.replace("mysql-test", "mysql");
        assert!(validate_environment_target(Environment::Test, &other_host, schema, account).is_err());
    }

    #[test]
    fn accepts_a_percent_encoded_mysql_password() {
        assert!(
            validate_database_url(
                "mysql://clearsight_app:local%40secret@127.0.0.1:3307/clearsight_dev",
                "clearsight_dev",
                "clearsight_app",
            )
            .is_ok()
        );
    }

    #[test]
    fn rejects_root_other_drivers_and_mismatched_schemas() {
        for url in [
            "mysql://root:local@127.0.0.1:3307/clearsight_dev",
            "postgres://clearsight_app:local@127.0.0.1:3307/clearsight_dev",
            "mysql://clearsight_app:local@127.0.0.1:3307/other",
        ] {
            assert!(validate_database_url(url, "clearsight_dev", "clearsight_app").is_err());
        }
        assert!(
            validate_database_url(
                "mysql://root:local@127.0.0.1:3307/clearsight_dev",
                "clearsight_dev",
                "root",
            )
            .is_err()
        );
    }
}
