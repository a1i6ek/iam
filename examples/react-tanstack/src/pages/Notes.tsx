import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { useAuth } from 'react-oidc-context'
import { api, type Note } from '../api'

export function Notes() {
  const token = useAuth().user?.access_token
  const queryClient = useQueryClient()
  const [text, setText] = useState('')
  const notes = useQuery({
    queryKey: ['notes'],
    queryFn: () => api<{ notes: Note[] }>(token, '/api/notes'),
  })
  const add = useMutation({
    mutationFn: (text: string) => api(token, '/api/notes', { method: 'POST', body: { text } }),
    onSuccess: () => {
      setText('')
      return queryClient.invalidateQueries({ queryKey: ['notes'] })
    },
  })
  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (text.trim()) add.mutate(text.trim())
  }
  return (
    <section>
      <h1>Notes</h1>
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
      {add.error && <p className="error">{add.error.message}</p>}
      {notes.error && <p className="error">{notes.error.message}</p>}
      <ul>
        {notes.data?.notes.map((note, index) => (
          <li key={index}>{note.text}</li>
        ))}
        {notes.data?.notes.length === 0 && <li>No notes yet.</li>}
      </ul>
    </section>
  )
}
