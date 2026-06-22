import React from 'react'
import { NavLink, useNavigate } from 'react-router-dom'
import { useAuth } from '../App'

export default function Navbar() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <nav className="navbar">
      <div className="nav-brand">
        <span className="nav-logo">🎓</span>
        <span className="nav-title">Course Search</span>
      </div>

      <div className="nav-links">
        <NavLink to="/" end className={({ isActive }) => isActive ? 'nav-link active' : 'nav-link'}>
          💬 AI Chat
        </NavLink>
        <NavLink to="/courses" className={({ isActive }) => isActive ? 'nav-link active' : 'nav-link'}>
          📚 Courses
        </NavLink>
        <NavLink to="/paths" className={({ isActive }) => isActive ? 'nav-link active' : 'nav-link'}>
          🗺️ Learning Paths
        </NavLink>
      </div>

      <div className="nav-user">
        <span className="user-badge">{user?.role === 'admin' ? '🔑' : '👤'}</span>
        <span className="username">{user?.username}</span>
        <button className="btn btn-ghost" onClick={handleLogout}>Sign out</button>
      </div>
    </nav>
  )
}
