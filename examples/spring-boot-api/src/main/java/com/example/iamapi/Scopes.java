package com.example.iamapi;

import java.util.ArrayList;
import java.util.List;

import org.springframework.security.oauth2.jwt.Jwt;

/** What an IAM access token allows, and who its person is to IAM's roles. */
final class Scopes {

	private Scopes() {
	}

	/** The token's scopes: its permissions. */
	static List<String> of(Jwt token) {
		var scope = token.getClaimAsString("scope");
		return scope == null || scope.isBlank() ? List.of() : List.of(scope.split(" "));
	}

	/**
	 * The person's roles, when the app asked for the roles scope: global_roles
	 * across every application, then roles, the application's own.
	 */
	static List<String> roles(Jwt token) {
		var roles = new ArrayList<String>();
		for (var claim : List.of("global_roles", "roles")) {
			var held = token.getClaimAsStringList(claim);
			if (held != null) {
				roles.addAll(held);
			}
		}
		return roles;
	}
}
