package com.example.iamapi;

import java.time.Instant;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CopyOnWriteArrayList;

import org.springframework.http.HttpStatus;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;

import jakarta.validation.Valid;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * Each person's notes, kept in memory by their subject: an API keys its data
 * on sub, never on an address, which can change. The scopes are checked in
 * SecurityConfig.
 */
@RestController
public class NotesController {

	public record Note(String text, Instant createdAt) {
	}

	public record NewNote(@NotBlank @Size(max = 1000) String text) {
	}

	private final Map<String, List<Note>> notes = new ConcurrentHashMap<>();

	@GetMapping("/api/notes")
	Map<String, List<Note>> list(@AuthenticationPrincipal Jwt caller) {
		return Map.of("notes", notes.getOrDefault(caller.getSubject(), List.of()));
	}

	@PostMapping("/api/notes")
	@ResponseStatus(HttpStatus.CREATED)
	Note add(@AuthenticationPrincipal Jwt caller, @Valid @RequestBody NewNote body) {
		var note = new Note(body.text().strip(), Instant.now());
		notes.computeIfAbsent(caller.getSubject(), subject -> new CopyOnWriteArrayList<>()).add(note);
		return note;
	}
}
