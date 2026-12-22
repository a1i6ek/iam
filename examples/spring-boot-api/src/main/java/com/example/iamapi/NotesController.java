package com.example.iamapi;

import java.time.Instant;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.CopyOnWriteArrayList;

import org.springframework.http.HttpStatus;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.server.ResponseStatusException;

import jakarta.validation.Valid;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * Everyone's notes, in memory. An API keys its data on sub, never on an
 * address, which can change.
 *
 * <p>The permissions, each a scope on the token (routes in SecurityConfig):
 * notes.read lists your own notes; notes.write adds notes and deletes your
 * own; notes.manage lists everyone's and deletes anyone's (a moderator).
 */
@RestController
public class NotesController {

	/** owner is the author's sub. */
	public record Note(String id, String owner, String text, Instant createdAt) {
	}

	public record NewNote(@NotBlank @Size(max = 1000) String text) {
	}

	private final List<Note> notes = new CopyOnWriteArrayList<>();

	@GetMapping("/api/notes")
	Map<String, List<Note>> mine(@AuthenticationPrincipal Jwt caller) {
		return Map.of("notes", notes.stream().filter(note -> note.owner().equals(caller.getSubject())).toList());
	}

	/** Everyone's: notes.manage only. */
	@GetMapping("/api/admin/notes")
	Map<String, List<Note>> all() {
		return Map.of("notes", List.copyOf(notes));
	}

	@PostMapping("/api/notes")
	@ResponseStatus(HttpStatus.CREATED)
	Note add(@AuthenticationPrincipal Jwt caller, @Valid @RequestBody NewNote body) {
		var note = new Note(UUID.randomUUID().toString(), caller.getSubject(), body.text().strip(), Instant.now());
		notes.add(note);
		return note;
	}

	/**
	 * Its author may delete a note, anyone else only with notes.manage: a
	 * permission that depends on the data is checked here, beside it.
	 */
	@DeleteMapping("/api/notes/{id}")
	@ResponseStatus(HttpStatus.NO_CONTENT)
	void delete(@AuthenticationPrincipal Jwt caller, @PathVariable String id) {
		var note = notes.stream().filter(n -> n.id().equals(id)).findFirst()
			.orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND, "there is no such note"));
		if (!note.owner().equals(caller.getSubject()) && !Scopes.of(caller).contains("notes.manage")) {
			throw new AccessDeniedException("this needs the notes.manage scope");
		}
		notes.remove(note);
	}
}
