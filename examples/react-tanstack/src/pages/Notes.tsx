import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { useAuth } from 'react-oidc-context'
import { api, type Me, type Note } from '../api'

/**
 * The person's notes (notes.read), or everyone's for a moderator
 * (notes.manage). The page shows what the token allows; the API decides.
 */
export function Notes() {
  const token = useAuth().user?.access_token
  const queryClient = useQueryClient()
  const [text, setText] = useState('')
  const me = useQuery({ queryKey: ['me'], queryFn: () => api<Me>(token, '/api/me') })
  const moderator = me.data?.token.scopes.includes('notes.manage') ?? false
  const notes = useQuery({
    queryKey: ['notes', moderator],
    queryFn: () => api<{ notes: Note[] }>(token, moderator ? '/api/admin/notes' : '/api/notes'),
    enabled: me.isSuccess,
  })
  const refresh = () => queryClient.invalidateQueries({ queryKey: ['notes'] })
  const add = useMutation({
    mutationFn: (text: string) => api(token, '/api/notes', { method: 'POST', body: { text } }),
    onSuccess: () => {
      setText('')
      return refresh()
    },
  })
  // Its author may (notes.write); anyone else needs notes.manage, which the API checks.
  const remove = useMutation({
    mutationFn: (id: string) => api(token, `/api/notes/${encodeURIComponent(id)}`, { method: 'DELETE' }),
    onSuccess: refresh,
  })
  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (text.trim()) add.mutate(text.trim())
  }
  const subject = me.data?.token.sub
  return (
    <section>
      <h1>Notes</h1>
      {moderator && (
        <p>
          Your token holds <code>notes.manage</code>: these are everyone's notes, and you may delete any.
        </p>
      )}
      <form onSubmit={submit}>
        <input
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="A note"
          aria-label="Note"
          maxLength={1000}
        />
        <button disabled={add.isPending}>Add</button>
      </form>
      {[add.error, remove.error, me.error, notes.error].map(
        (error, index) =>
          error && (
            <p className="error" key={index}>
              {error.message}
            </p>
          ),
      )}
      <ul>
        {notes.data?.notes.map((note) => (
          <li key={note.id}>
            {note.text} {note.owner !== subject && <small>by {note.owner}</small>}{' '}
            {(note.owner === subject || moderator) && (
              <button onClick={() => remove.mutate(note.id)} disabled={remove.isPending}>
                Delete
              </button>
            )}
          </li>
        ))}
        {notes.data?.notes.length === 0 && <li>No notes yet.</li>}
      </ul>
    </section>
  )
}
