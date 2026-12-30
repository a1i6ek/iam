package com.example.iamapi;

import static org.hamcrest.Matchers.containsString;
import static org.hamcrest.Matchers.startsWith;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import com.jayway.jsonpath.JsonPath;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.context.properties.EnableConfigurationProperties;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

/** The permissions (scopes) each route needs, with IAM's token check stood in for. */
@WebMvcTest(NotesController.class)
@Import(SecurityConfig.class)
@EnableConfigurationProperties(IamProperties.class)
class NotesControllerTest {

	@Autowired
	MockMvc mvc;

	@MockitoBean
	JwtDecoder decoder;

	// IAM's client registration needs IAM itself (discovery); none is used here.
	@MockitoBean
	ClientRegistrationRepository registrations;

	@Test
	void aRequestWithoutATokenIsRefused() throws Exception {
		mvc.perform(get("/api/notes")).andExpect(status().isUnauthorized())
			.andExpect(header().string("WWW-Authenticate", startsWith("Bearer")))
			.andExpect(jsonPath("$.error").value("invalid_request"));
	}

	@Test
	void readingNeedsNotesRead() throws Exception {
		mvc.perform(get("/api/notes").with(jwt().authorities(new SimpleGrantedAuthority("SCOPE_notes.write"))))
			.andExpect(status().isForbidden())
			.andExpect(header().string("WWW-Authenticate", containsString("insufficient_scope")))
			.andExpect(jsonPath("$.error").value("insufficient_scope"));
		mvc.perform(get("/api/notes").with(jwt().authorities(new SimpleGrantedAuthority("SCOPE_notes.read"))))
			.andExpect(status().isOk());
	}

	@Test
	void eachPersonSeesOnlyTheirOwnNotes() throws Exception {
		var write = new SimpleGrantedAuthority("SCOPE_notes.write");
		var read = new SimpleGrantedAuthority("SCOPE_notes.read");
		mvc.perform(post("/api/notes").contentType(MediaType.APPLICATION_JSON).content("{\"text\":\"Ada's\"}")
			.with(jwt().jwt(j -> j.subject("ada")).authorities(write))).andExpect(status().isCreated())
			.andExpect(jsonPath("$.created_at").exists());

		mvc.perform(get("/api/notes").with(jwt().jwt(j -> j.subject("ada")).authorities(read)))
			.andExpect(jsonPath("$.notes.length()").value(1));
		mvc.perform(get("/api/notes").with(jwt().jwt(j -> j.subject("grace")).authorities(read)))
			.andExpect(jsonPath("$.notes.length()").value(0));
	}

	@Test
	void anEmptyNoteIsRefused() throws Exception {
		mvc.perform(post("/api/notes").contentType(MediaType.APPLICATION_JSON).content("{\"text\":\"  \"}")
			.with(jwt().authorities(new SimpleGrantedAuthority("SCOPE_notes.write")))).andExpect(status().isBadRequest())
			.andExpect(jsonPath("$.error").value("invalid_request"));
	}

	/**
	 * notes.write deletes only one's own notes; notes.manage anyone's, and
	 * lists them all.
	 */
	@Test
	void deletingAnotherPersonsNoteNeedsNotesManage() throws Exception {
		var write = new SimpleGrantedAuthority("SCOPE_notes.write");
		var manage = new SimpleGrantedAuthority("SCOPE_notes.manage");
		var added = mvc.perform(post("/api/notes").contentType(MediaType.APPLICATION_JSON).content("{\"text\":\"Ada's\"}")
			.with(jwt().jwt(j -> j.subject("ada")).authorities(write))).andReturn().getResponse().getContentAsString();
		String id = JsonPath.read(added, "$.id");

		mvc.perform(delete("/api/notes/" + id).with(jwt().jwt(j -> j.subject("grace").claim("scope", "notes.write")).authorities(write)))
			.andExpect(status().isForbidden());
		mvc.perform(get("/api/admin/notes").with(jwt().authorities(write))).andExpect(status().isForbidden());
		mvc.perform(get("/api/admin/notes").with(jwt().authorities(manage)))
			.andExpect(status().isOk()).andExpect(jsonPath("$.notes.length()").value(1));
		mvc.perform(delete("/api/notes/" + id)
			.with(jwt().jwt(j -> j.subject("mod").claim("scope", "notes.write notes.manage")).authorities(write, manage)))
			.andExpect(status().isNoContent());
		mvc.perform(delete("/api/notes/" + id).with(jwt().jwt(j -> j.subject("ada")).authorities(write)))
			.andExpect(status().isNotFound());
	}
}
