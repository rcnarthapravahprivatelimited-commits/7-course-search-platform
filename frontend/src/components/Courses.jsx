import React, { useEffect, useState } from 'react'
import { coursesAPI } from '../services/api'

const DIFFICULTY_COLOR = {
  beginner: '#22c55e',
  intermediate: '#f59e0b',
  advanced: '#ef4444',
}

export default function Courses() {
  const [courses, setCourses] = useState([])
  const [filtered, setFiltered] = useState([])
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('All')
  const [difficulty, setDifficulty] = useState('All')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    coursesAPI.list().then((res) => {
      setCourses(res.data.courses || [])
      setFiltered(res.data.courses || [])
      setLoading(false)
    }).catch(() => setLoading(false))
  }, [])

  useEffect(() => {
    let result = courses
    if (search) {
      const q = search.toLowerCase()
      result = result.filter(
        (c) => c.title.toLowerCase().includes(q) || c.description?.toLowerCase().includes(q)
      )
    }
    if (category !== 'All') result = result.filter((c) => c.category === category)
    if (difficulty !== 'All') result = result.filter((c) => c.difficulty === difficulty)
    setFiltered(result)
  }, [search, category, difficulty, courses])

  const categories = ['All', ...new Set(courses.map((c) => c.category).filter(Boolean))]
  const difficulties = ['All', 'beginner', 'intermediate', 'advanced']

  if (loading) return <div className="loading">Loading courses...</div>

  return (
    <div className="page">
      <div className="page-header">
        <h1>Course Catalogue</h1>
        <p>{filtered.length} of {courses.length} courses</p>
      </div>

      <div className="filters">
        <input
          className="filter-search"
          type="text"
          placeholder="Search courses..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
        <select value={category} onChange={(e) => setCategory(e.target.value)}>
          {categories.map((c) => <option key={c}>{c}</option>)}
        </select>
        <select value={difficulty} onChange={(e) => setDifficulty(e.target.value)}>
          {difficulties.map((d) => <option key={d}>{d}</option>)}
        </select>
      </div>

      <div className="course-grid">
        {filtered.map((course) => (
          <div key={course.id} className="course-card">
            <div className="course-card-header">
              <span
                className="difficulty-badge"
                style={{ background: DIFFICULTY_COLOR[course.difficulty] }}
              >
                {course.difficulty}
              </span>
              <span className="category-tag">{course.category}</span>
            </div>
            <h3 className="course-title">{course.title}</h3>
            <p className="course-desc">{course.description}</p>
            <div className="course-meta">
              <span>⏱ {course.duration_hours}h</span>
              <span>👤 {course.instructor}</span>
            </div>
            {course.tags?.length > 0 && (
              <div className="tags">
                {course.tags.slice(0, 4).map((t) => (
                  <span key={t} className="tag">{t}</span>
                ))}
              </div>
            )}
          </div>
        ))}
      </div>

      {filtered.length === 0 && (
        <div className="empty-state">No courses match your filters.</div>
      )}
    </div>
  )
}
