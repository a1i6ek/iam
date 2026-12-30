package com.example.iamapi;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpMethod;
import org.springframework.security.config.Customizer;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.web.cors.CorsConfiguration;
import org.springframework.web.cors.CorsConfigurationSource;
import org.springframework.web.cors.UrlBasedCorsConfigurationSource;

import java.util.List;

/**
 * Which route needs which permission. A permission is a scope on the token,
 * which Spring turns into a SCOPE_… authority. Where the API enforces roles
 * in IAM, a scope is granted only when one of the person's roles grants it,
 * so checking the scope is checking the role.
 */
@Configuration
public class SecurityConfig {

	@Bean
	SecurityFilterChain api(HttpSecurity http) throws Exception {
		http.authorizeHttpRequests(routes -> routes
				.requestMatchers("/actuator/health", "/api/health").permitAll()
				// Notes, each route needing its permission; deleting checks the owner too.
				.requestMatchers(HttpMethod.GET, "/api/notes").hasAuthority("SCOPE_notes.read")
				.requestMatchers(HttpMethod.POST, "/api/notes").hasAuthority("SCOPE_notes.write")
				.requestMatchers(HttpMethod.DELETE, "/api/notes/*").hasAuthority("SCOPE_notes.write")
				.requestMatchers("/api/admin/**").hasAuthority("SCOPE_notes.manage")
				// The person's IAM account, through IAM's My API.
				.requestMatchers(HttpMethod.GET, "/api/account/**").hasAuthority("SCOPE_my.read")
				.requestMatchers("/api/account/**").hasAuthority("SCOPE_my.write")
				.anyRequest().authenticated())
			.oauth2ResourceServer(server -> server.jwt(Customizer.withDefaults())
				.authenticationEntryPoint(Problems::unauthorized)
				.accessDeniedHandler(Problems::forbidden))
			// Bearer tokens only: no session, no cookie, so no CSRF to guard.
			.sessionManagement(session -> session.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
			.csrf(csrf -> csrf.disable())
			.cors(Customizer.withDefaults());
		return http.build();
	}

	/** Browser apps calling from another origin send the token in a header, never a cookie. */
	@Bean
	CorsConfigurationSource corsConfigurationSource(IamProperties iam) {
		var cors = new CorsConfiguration();
		cors.setAllowedOrigins(iam.corsOrigins());
		cors.setAllowedMethods(List.of("GET", "POST", "PATCH", "DELETE"));
		cors.setAllowedHeaders(List.of("Authorization", "Content-Type"));
		cors.setAllowCredentials(false);
		var source = new UrlBasedCorsConfigurationSource();
		source.registerCorsConfiguration("/api/**", cors);
		return source;
	}
}
