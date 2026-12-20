package com.example.iamapi;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.boot.context.properties.EnableConfigurationProperties;

/**
 * An API protected by IAM: it takes only IAM's access tokens issued for it,
 * reads who is calling, keeps each person's notes, and manages their IAM
 * account through IAM's My API with a token exchanged for theirs.
 */
@SpringBootApplication
@EnableConfigurationProperties(IamProperties.class)
public class IamExampleApiApplication {

	public static void main(String[] args) {
		SpringApplication.run(IamExampleApiApplication.class, args);
	}
}
