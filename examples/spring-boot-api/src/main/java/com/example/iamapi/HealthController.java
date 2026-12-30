package com.example.iamapi;

import java.util.Map;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

/** Whether the API is up, for anyone who asks: no token needed. */
@RestController
public class HealthController {

	@GetMapping("/api/health")
	Map<String, String> health() {
		return Map.of("status", "ok");
	}
}
