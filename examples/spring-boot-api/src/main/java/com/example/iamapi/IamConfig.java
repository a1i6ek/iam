package com.example.iamapi;

import java.net.http.HttpClient;
import java.time.Duration;

import org.springframework.boot.http.client.ClientHttpRequestFactoryBuilder;
import org.springframework.boot.http.client.HttpClientSettings;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.http.client.ClientHttpRequestFactory;
import org.springframework.http.converter.FormHttpMessageConverter;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClient;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClientManager;
import org.springframework.security.oauth2.client.TokenExchangeOAuth2AuthorizedClientProvider;
import org.springframework.security.oauth2.client.endpoint.RestClientTokenExchangeTokenResponseClient;
import org.springframework.security.oauth2.client.http.OAuth2ErrorResponseErrorHandler;
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository;
import org.springframework.security.oauth2.client.web.DefaultOAuth2AuthorizedClientManager;
import org.springframework.security.oauth2.client.web.OAuth2AuthorizedClientRepository;
import org.springframework.security.oauth2.client.web.client.OAuth2ClientHttpRequestInterceptor;
import org.springframework.security.oauth2.core.OAuth2AccessToken;
import org.springframework.security.oauth2.core.http.converter.OAuth2AccessTokenResponseHttpMessageConverter;
import org.springframework.security.oauth2.jose.jws.SignatureAlgorithm;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtValidators;
import org.springframework.security.oauth2.jwt.NimbusJwtDecoder;
import org.springframework.security.core.Authentication;
import org.springframework.web.client.RestClient;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

/** How the API checks IAM's tokens and calls IAM's My API. */
@Configuration
public class IamConfig {

	/** IAM's My API: the person's own account. It takes only a token for it. */
	static final String MY_API = "urn:iam:my-api";

	/**
	 * The HTTP client every RestClient here uses: the JDK's, over HTTP/1.1.
	 * Over plain http the JDK client asks to upgrade to HTTP/2 (h2c), which
	 * a Node server in front of IAM, as in development, never answers.
	 */
	@Bean
	ClientHttpRequestFactoryBuilder<?> httpClients() {
		return ClientHttpRequestFactoryBuilder.jdk()
			.withHttpClientCustomizer(client -> client.version(HttpClient.Version.HTTP_1_1));
	}

	private static ClientHttpRequestFactory requestFactory(ClientHttpRequestFactoryBuilder<?> builder) {
		return builder.build(HttpClientSettings.defaults()
			.withConnectTimeout(Duration.ofSeconds(5))
			.withReadTimeout(Duration.ofSeconds(10)));
	}

	/**
	 * IAM's access tokens (RFC 9068): signed ES256 by a key in IAM's JWKS
	 * (found through discovery and refetched for a key it does not know),
	 * typ at+jwt, iss exactly the issuer, aud holding this API's identifier,
	 * and exp, iat, sub and client_id present.
	 */
	@Bean
	JwtDecoder jwtDecoder(IamProperties iam) {
		NimbusJwtDecoder decoder = NimbusJwtDecoder.withIssuerLocation(iam.issuer())
			.jwsAlgorithm(SignatureAlgorithm.ES256)
			// The at+jwt type is checked by the validator below.
			.validateType(false)
			.build();
		decoder.setJwtValidator(JwtValidators.createAtJwtValidator()
			.issuer(iam.issuer())
			.audience(iam.audience())
			.build());
		return decoder;
	}

	/**
	 * Exchanges the caller's token for one for the My API (RFC 8693). IAM
	 * allows it only by a rule an administrator made (APIs, My API, Token
	 * exchange); the token it issues holds only the scopes the caller's held
	 * under the same names (my.read, my.write), acts for the same person and
	 * ends with their token.
	 */
	@Bean
	OAuth2AuthorizedClientManager authorizedClientManager(ClientRegistrationRepository registrations,
			ClientHttpRequestFactoryBuilder<?> httpClients) {
		var tokenClient = new RestClientTokenExchangeTokenResponseClient();
		// Spring Security's own client for the token endpoint, as its
		// reference documents it, on the HTTP client above.
		tokenClient.setRestClient(RestClient.builder()
			.requestFactory(requestFactory(httpClients))
			.configureMessageConverters(converters -> converters
				.addCustomConverter(new FormHttpMessageConverter())
				.addCustomConverter(new OAuth2AccessTokenResponseHttpMessageConverter()))
			.defaultStatusHandler(new OAuth2ErrorResponseErrorHandler())
			.build());
		tokenClient.setParametersCustomizer(parameters -> parameters.set("resource", MY_API));

		var exchange = new TokenExchangeOAuth2AuthorizedClientProvider();
		exchange.setAccessTokenResponseClient(tokenClient);
		// Spring would send the caller's Jwt as token type jwt; IAM takes it
		// as what it is, an access token.
		exchange.setSubjectTokenResolver(context -> context.getPrincipal().getPrincipal() instanceof Jwt jwt
				? new OAuth2AccessToken(OAuth2AccessToken.TokenType.BEARER, jwt.getTokenValue(), jwt.getIssuedAt(), jwt.getExpiresAt())
				: null);

		var manager = new DefaultOAuth2AuthorizedClientManager(registrations, new NothingKept());
		manager.setAuthorizedClientProvider(exchange);
		return manager;
	}

	/** Calls IAM's My API with an exchanged token, for the signed-in caller. */
	@Bean
	RestClient myApi(RestClient.Builder builder, IamProperties iam, OAuth2AuthorizedClientManager manager) {
		var interceptor = new OAuth2ClientHttpRequestInterceptor(manager);
		interceptor.setClientRegistrationIdResolver(request -> "my-api");
		return builder.baseUrl(iam.myApiUrl() + "/api/v1/my")
			.defaultHeader(HttpHeaders.ACCEPT, MediaType.APPLICATION_JSON_VALUE)
			.requestInterceptor(interceptor)
			.build();
	}

	/**
	 * Each call exchanges the token it came with: kept per person, an
	 * exchanged token would outlive a narrower one sent later.
	 */
	static final class NothingKept implements OAuth2AuthorizedClientRepository {

		@Override
		public <T extends OAuth2AuthorizedClient> T loadAuthorizedClient(String registrationId, Authentication principal,
				HttpServletRequest request) {
			return null;
		}

		@Override
		public void saveAuthorizedClient(OAuth2AuthorizedClient client, Authentication principal,
				HttpServletRequest request, HttpServletResponse response) {
		}

		@Override
		public void removeAuthorizedClient(String registrationId, Authentication principal, HttpServletRequest request,
				HttpServletResponse response) {
		}
	}
}
