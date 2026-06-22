import React, { useState, useRef, useEffect } from 'react'
import ReactMarkdown from 'react-markdown'
import { chatAPI } from '../services/api'
import { useAuth } from '../App'

const SUGGESTIONS = [
  'What Python courses are available for beginners?',
  'I want to become an AI engineer — what learning path should I follow?',
  'What should I learn before taking Advanced MCP Patterns?',
  'How does Graph RAG work?',
  'Show me courses about Docker and Kubernetes',
]

export default function Chat() {
  const [messages, setMessages] = useState([
    {
      role: 'assistant',
      content: "👋 Hi! I'm your AI course advisor. I can search courses, recommend learning paths, and answer questions using the knowledge base. What would you like to learn?",
      intent: null,
    },
  ])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const bottomRef = useRef(null)
  const { user } = useAuth()

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  async function sendMessage(query) {
    const text = query || input.trim()
    if (!text || loading) return

    const userMsg = { role: 'user', content: text }
    setMessages((prev) => [...prev, userMsg])
    setInput('')
    setLoading(true)

    try {
      const res = await chatAPI.send(text)
      setMessages((prev) => [
        ...prev,
        {
          role: 'assistant',
          content: res.data.answer,
          intent: res.data.intent,
        },
      ])
    } catch (err) {
      setMessages((prev) => [
        ...prev,
        {
          role: 'assistant',
          content: '⚠️ Sorry, I encountered an error. Please try again.',
          intent: null,
          error: true,
        },
      ])
    } finally {
      setLoading(false)
    }
  }

  function handleKeyDown(e) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      sendMessage()
    }
  }

  const intentLabel = {
    course_search: '🔍 Course Search',
    learning_path: '🗺️ Learning Path',
    general: '💡 General',
  }

  return (
    <div className="chat-page">
      <div className="chat-container">
        <div className="messages">
          {messages.map((msg, i) => (
            <div key={i} className={`message message-${msg.role} ${msg.error ? 'message-error' : ''}`}>
              <div className="message-avatar">
                {msg.role === 'user' ? (user?.username?.[0]?.toUpperCase() || 'U') : '🤖'}
              </div>
              <div className="message-body">
                {msg.intent && (
                  <span className="intent-badge">{intentLabel[msg.intent] || msg.intent}</span>
                )}
                <div className="message-content">
                  {msg.role === 'assistant'
                    ? <ReactMarkdown>{msg.content}</ReactMarkdown>
                    : <p>{msg.content}</p>
                  }
                </div>
              </div>
            </div>
          ))}

          {loading && (
            <div className="message message-assistant">
              <div className="message-avatar">🤖</div>
              <div className="message-body">
                <div className="typing-indicator">
                  <span></span><span></span><span></span>
                </div>
              </div>
            </div>
          )}
          <div ref={bottomRef} />
        </div>

        {messages.length === 1 && (
          <div className="suggestions">
            <p className="suggestions-label">Try asking:</p>
            <div className="suggestion-chips">
              {SUGGESTIONS.map((s, i) => (
                <button key={i} className="chip" onClick={() => sendMessage(s)}>
                  {s}
                </button>
              ))}
            </div>
          </div>
        )}

        <div className="chat-input-area">
          <textarea
            className="chat-input"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Ask about courses, learning paths, or AI topics..."
            rows={2}
            disabled={loading}
          />
          <button
            className="btn btn-primary send-btn"
            onClick={() => sendMessage()}
            disabled={loading || !input.trim()}
          >
            {loading ? '⏳' : '↑'}
          </button>
        </div>
      </div>
    </div>
  )
}
