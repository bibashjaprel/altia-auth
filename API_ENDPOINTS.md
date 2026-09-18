# Altia Auth API Endpoints

Endpoints marked [done] are implemented; the rest are planned.

# 1. User Registration & Login
POST   /auth/register               # Register new user (email, password, name) [done]
POST   /auth/login                  # Authenticate user, return JWT & refresh token, records last_login_at [done]
POST   /auth/social-login           # OAuth login (Google, GitHub, etc.)
POST   /auth/logout                 # Logout user, revoke refresh token [done]

# 2. Token Management
POST   /auth/refresh                # Rotate refresh token, issue new access/refresh pair [done]
POST   /auth/revoke                 # Revoke token (logout or admin revoke)

# 3. Forgot / Reset Password
POST   /auth/forgot-password        # Request password reset, send email with token
POST   /auth/reset-password         # Reset password using token
POST   /auth/verify-token           # Verify reset token validity

# 4. Email Verification
GET    /auth/verify-email           # Verify email using token sent at registration
POST   /auth/resend-verification    # Resend email verification token

# 5. User Profile & Management
GET    /auth/user                   # Get current logged-in user info (JWT required) [done]
PUT    /auth/user                   # Update user profile (password, name, etc.)
GET    /auth/users                  # Admin-only: list all users
DELETE /auth/users/:id              # Admin-only: delete a user

# 6. Roles & Permissions (Admin)
GET    /auth/admin/roles            # List roles (admin-only)
POST   /auth/admin/roles            # Create new role (admin-only)
GET    /auth/admin/users            # Admin-only: list all users with details
DELETE /auth/admin/users/:id        # Admin-only: delete a user

# 7. Misc / Optional
POST   /auth/check-email            # Check if email is already registered
POST   /auth/check-username         # Optional: check username availability
GET    /auth/activity               # Track login/logout activity (optional)

Gin + PostgreSQL + JWT + Redis, secure password hashing (bcrypt), input validation, rate limiting.
