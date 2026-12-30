package com.example.iamapi;

import java.io.IOException;
import java.util.Map;

import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.core.AuthenticationException;
import org.springframework.security.oauth2.core.OAuth2AuthenticationException;
import org.springframework.security.oauth2.server.resource.web.BearerTokenAuthenticationEntryPoint;
import org.springframework.security.oauth2.server.resource.web.access.BearerTokenAccessDeniedHandler;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.client.ResourceAccessException;
import org.springframework.web.server.ResponseStatusException;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

/**
 * Every refusal answers {"error", "detail"}: a code for the app and a
 * sentence for the person. Spring Security's own handlers set the status and
 * the WWW-Authenticate header (RFC 6750) and leave the body empty.
 */
@RestControllerAdvice
public class Problems {

	private static final BearerTokenAuthenticationEntryPoint ENTRY_POINT = new BearerTokenAuthenticationEntryPoint();

	private static final BearerTokenAccessDeniedHandler DENIED = new BearerTokenAccessDeniedHandler();

	/** 401: no access token, or not one for this API. */
	static void unauthorized(HttpServletRequest request, HttpServletResponse response, AuthenticationException e)
			throws IOException {
		ENTRY_POINT.commence(request, response, e);
		if (e instanceof OAuth2AuthenticationException) {
			write(response, "invalid_token", "the access token is invalid or has expired");
		} else {
			write(response, "invalid_request", "send an access token as Authorization: Bearer");
		}
	}

	/** 403: a valid token without the permission (scope) the request needs. */
	static void forbidden(HttpServletRequest request, HttpServletResponse response, AccessDeniedException e)
			throws IOException {
		DENIED.handle(request, response, e);
		write(response, "insufficient_scope", "the access token does not hold the permission this needs");
	}

	// The sentences are this class's own, with nothing in them to escape.
	private static void write(HttpServletResponse response, String error, String detail) throws IOException {
		response.setContentType(MediaType.APPLICATION_JSON_VALUE);
		response.getWriter().write("{\"error\":\"" + error + "\",\"detail\":\"" + detail + "\"}");
	}

	@ExceptionHandler({ MethodArgumentNotValidException.class, HttpMessageNotReadableException.class })
	ResponseEntity<Map<String, String>> unreadable(Exception e) {
		return ResponseEntity.badRequest()
			.body(Map.of("error", "invalid_request", "detail", "the request's body is not what this takes"));
	}

	/** IAM's My API did not answer. */
	@ExceptionHandler
	ResponseEntity<Map<String, String>> unreachable(ResourceAccessException e) {
		return ResponseEntity.status(HttpStatus.BAD_GATEWAY)
			.body(Map.of("error", "my_api_unreachable", "detail", "IAM did not answer"));
	}

	@ExceptionHandler
	ResponseEntity<Map<String, String>> refused(ResponseStatusException e) {
		var status = HttpStatus.valueOf(e.getStatusCode().value());
		return ResponseEntity.status(status)
			.body(Map.of("error", status.name().toLowerCase(), "detail", e.getReason() == null ? "" : e.getReason()));
	}
}
