package com.example.iamapi;

import java.util.LinkedHashMap;
import java.util.Map;

import org.springframework.core.ParameterizedTypeReference;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientResponseException;

/**
 * Who is calling, and their IAM account: what the apps show and change,
 * passed on to IAM's My API, which listens only beside IAM.
 */
@RestController
public class AccountController {

	private final RestClient myApi;
	private final RestClient plain;
	private final String userInfoUri;

	AccountController(RestClient myApi, RestClient.Builder builder, ClientRegistrationRepository registrations) {
		this.myApi = myApi;
		this.plain = builder.build();
		// Discovered with the my-api registration's provider.
		this.userInfoUri = registrations.findByRegistrationId("my-api").getProviderDetails().getUserInfoEndpoint().getUri();
	}

	/**
	 * The caller, from their token, and from IAM's userinfo, which takes the
	 * same token (it carries openid) and answers what its scopes allow.
	 */
	@GetMapping("/api/me")
	Map<String, Object> me(@AuthenticationPrincipal Jwt caller) {
		var answer = new LinkedHashMap<String, Object>();
		answer.put("token", Map.of("sub", caller.getSubject(), "client_id", caller.getClaimAsString("client_id"),
				"scopes", caller.getClaimAsString("scope").split(" ")));
		try {
			answer.put("userinfo", plain.get().uri(userInfoUri).headers(h -> h.setBearerAuth(caller.getTokenValue()))
				.retrieve().body(new ParameterizedTypeReference<Map<String, Object>>() {
				}));
		} catch (RestClientResponseException e) {
			answer.put("userinfo_error", e.getStatusCode().toString());
		}
		return answer;
	}

	@GetMapping("/api/account")
	ResponseEntity<String> profile() {
		return pass(HttpMethod.GET, "/me", null);
	}

	/** Takes {"first_name", "last_name"}. */
	@PatchMapping("/api/account")
	ResponseEntity<String> updateProfile(@RequestBody Map<String, Object> body) {
		return pass(HttpMethod.PATCH, "/me", body);
	}

	@GetMapping("/api/account/sessions")
	ResponseEntity<String> sessions() {
		return pass(HttpMethod.GET, "/sessions", null);
	}

	@DeleteMapping("/api/account/sessions/{id}")
	ResponseEntity<String> endSession(@PathVariable String id) {
		return pass(HttpMethod.DELETE, "/sessions/{id}", null, id);
	}

	/** Answers with what the My API answered, its problems included. */
	private ResponseEntity<String> pass(HttpMethod method, String path, Object body, Object... variables) {
		var request = myApi.method(method).uri(path, variables);
		if (body != null) {
			request = request.body(body);
		}
		return request.exchange((req, res) -> ResponseEntity.status(res.getStatusCode())
			.headers(h -> h.setContentType(res.getHeaders().getContentType()))
			.body(res.bodyTo(String.class)));
	}
}
