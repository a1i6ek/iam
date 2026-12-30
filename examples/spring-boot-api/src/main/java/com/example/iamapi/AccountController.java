package com.example.iamapi;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

import org.springframework.core.ParameterizedTypeReference;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository;
import org.springframework.security.oauth2.core.OAuth2AuthorizationException;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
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
		var token = new LinkedHashMap<String, Object>();
		token.put("sub", caller.getSubject());
		token.put("client_id", caller.getClaimAsString("client_id"));
		token.put("scopes", Scopes.of(caller));
		token.put("roles", Scopes.roles(caller));
		token.put("sid", caller.getClaimAsString("sid"));
		answer.put("token", token);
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

	/** Takes {"current_password", "new_password"}; ends every session and token of the account. */
	@PostMapping("/api/account/password")
	ResponseEntity<String> changePassword(@RequestBody Map<String, Object> body) {
		return pass(HttpMethod.POST, "/password", body);
	}

	/**
	 * Deletes the account in a week, unless kept: {"current_password"} where it
	 * has one. Answers with the account, its delete_after set.
	 */
	@DeleteMapping("/api/account")
	ResponseEntity<String> deleteAccount(@RequestBody(required = false) Map<String, Object> body) {
		return pass(HttpMethod.DELETE, "/me", body == null ? Map.of() : body);
	}

	/** Keeps an account asked to be deleted. */
	@DeleteMapping("/api/account/deletion")
	ResponseEntity<String> keepAccount() {
		return pass(HttpMethod.DELETE, "/me/deletion", null);
	}

	/** The social accounts the person signs in with. */
	@GetMapping("/api/account/connections")
	ResponseEntity<String> connections() {
		return pass(HttpMethod.GET, "/connections", null);
	}

	/**
	 * Where the person is signed in, the one the caller's token was issued in
	 * (its sid) marked current: the My API marks one only for IAM's own
	 * account app. The app can then keep "sign out" off its own.
	 */
	@GetMapping("/api/account/sessions")
	Map<String, Object> sessions(@AuthenticationPrincipal Jwt caller) {
		var answer = myApi.get().uri("/sessions").retrieve().body(new ParameterizedTypeReference<Map<String, List<Map<String, Object>>>>() {
		});
		var sid = caller.getClaimAsString("sid");
		var sessions = answer == null ? List.<Map<String, Object>>of() : answer.getOrDefault("sessions", List.of());
		for (var session : sessions) {
			session.put("current", sid != null && sid.equals(session.get("id")));
		}
		return Map.of("sessions", sessions);
	}

	@DeleteMapping("/api/account/sessions/{id}")
	ResponseEntity<String> endSession(@PathVariable String id) {
		return pass(HttpMethod.DELETE, "/sessions/{id}", null, id);
	}

	/** Applications that can still act for the person. */
	@GetMapping("/api/account/applications")
	ResponseEntity<String> applications() {
		return pass(HttpMethod.GET, "/connected-applications", null);
	}

	@DeleteMapping("/api/account/applications/{clientId}")
	ResponseEntity<String> disconnect(@PathVariable String clientId) {
		return pass(HttpMethod.DELETE, "/connected-applications/{clientId}", null, clientId);
	}

	/**
	 * IAM refused to exchange the caller's token. invalid_grant or
	 * invalid_request: it passed this API's checks but IAM no longer takes it
	 * (signed out, a new password, the account blocked), and a 401 tells the
	 * app to refresh or sign in again. Anything else is this API's setup.
	 */
	@ExceptionHandler(OAuth2AuthorizationException.class)
	ResponseEntity<Map<String, String>> exchangeRefused(OAuth2AuthorizationException e) {
		var code = e.getError().getErrorCode();
		if ("invalid_grant".equals(code) || "invalid_request".equals(code)) {
			return ResponseEntity.status(HttpStatus.UNAUTHORIZED)
				.header(HttpHeaders.WWW_AUTHENTICATE, "Bearer error=\"invalid_token\"")
				.body(Map.of("error", "invalid_token", "detail", "IAM no longer takes this access token"));
		}
		return ResponseEntity.status(HttpStatus.BAD_GATEWAY)
			.body(Map.of("error", "exchange_failed", "detail", "IAM refused the exchange: " + code));
	}

	/** Answers with what the My API answered, its problems included. */
	private ResponseEntity<String> pass(HttpMethod method, String path, Object body, Object... variables) {
		var request = myApi.method(method).uri(path, variables);
		if (body != null) {
			request = request.body(body);
		}
		return request.exchange((req, res) -> ResponseEntity.status(res.getStatusCode())
			.headers(h -> {
				if (res.getHeaders().getContentType() != null) {
					h.setContentType(res.getHeaders().getContentType());
				}
			})
			.body(res.bodyTo(String.class)));
	}
}
