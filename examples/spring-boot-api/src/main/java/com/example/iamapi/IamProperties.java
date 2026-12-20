package com.example.iamapi;

import java.util.List;

import org.springframework.boot.context.properties.ConfigurationProperties;

/** What the API is told about IAM: application.yaml, from the environment or .env. */
@ConfigurationProperties("iam")
public record IamProperties(String issuer, String audience, String myApiUrl, List<String> corsOrigins) {

	public IamProperties {
		corsOrigins = corsOrigins == null ? List.of() : corsOrigins.stream().filter(o -> !o.isBlank()).toList();
	}
}
