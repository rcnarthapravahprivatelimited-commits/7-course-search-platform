import React, { useEffect, useState } from 'react'
import { pathsAPI, coursesAPI } from '../services/api'

export default function LearningPaths() {
  const [paths, setPaths] = useState([])
  const [courseMap, setCourseMap] = useState({})
  const [loading, setLoading] = useState(true)
  const [expanded, setExpanded] = useState(null)

  useEffect(() => {
    Promise.all([pathsAPI.list(), coursesAPI.list()]).then(([pRes, cRes]) => {
      setPaths(pRes.data.paths || [])
      const map = {}
      ;(cRes.data.courses || []).forEach((c) => { map[c.id] = c })
      setCourseMap(map)
      setLoading(false)
    }).catch(() => setLoading(false))
  }, [])

  if (loading) return <div className="loading">Loading learning paths...</div>

  const DIFF_COLOR = { beginner: '#22c55e', intermediate: '#f59e0b', advanced: '#ef4444' }

  return (
    <div className="page">
      <div className="page-header">
        <h1>Learning Paths</h1>
        <p>Structured journeys from beginner to expert</p>
      </div>

      <div className="paths-list">
        {paths.map((path) => (
          <div key={path.id} className="path-card">
            <div className="path-header" onClick={() => setExpanded(expanded === path.id ? null : path.id)}>
              <div className="path-info">
                <div className="path-title-row">
                  <h2 className="path-title">{path.title}</h2>
                  <span
                    className="difficulty-badge"
                    style={{ background: DIFF_COLOR[path.difficulty] }}
                  >
                    {path.difficulty}
                  </span>
                </div>
                <p className="path-desc">{path.description}</p>
                <div className="path-meta">
                  <span>📚 {path.course_ids?.length || 0} courses</span>
                  <span>⏱ {path.total_hours}h total</span>
                </div>
              </div>
              <span className="expand-icon">{expanded === path.id ? '▲' : '▼'}</span>
            </div>

            {expanded === path.id && (
              <div className="path-courses">
                <h4>Course Sequence</h4>
                <ol className="course-sequence">
                  {(path.course_ids || []).map((courseId, idx) => {
                    const course = courseMap[courseId]
                    if (!course) return null
                    return (
                      <li key={courseId} className="sequence-item">
                        <div className="sequence-number">{idx + 1}</div>
                        <div className="sequence-content">
                          <span className="sequence-title">{course.title}</span>
                          <span className="sequence-meta">
                            {course.difficulty} · {course.duration_hours}h · {course.instructor}
                          </span>
                        </div>
                      </li>
                    )
                  })}
                </ol>
              </div>
            )}
          </div>
        ))}
      </div>

      {paths.length === 0 && (
        <div className="empty-state">No learning paths available.</div>
      )}
    </div>
  )
}
