# Setup Instruction

- run `docker compose up --build`

# Design Questions

## 1. API Contract Decisions

- For POST and PATCH requests, I decided to only return success response to keep things simple instead of returning updated resources info
- For Get /menu only returns active menu items, but still return unavailable items to should stock availability

## 2. Versioning

- I would introduce a new route such as GET /v2/menu and leave /menu unchanged. v1 will only be removed once adoption of v2 complete

## 3. What woulld you do differently with more time

- I would implement status transition checker to ensure proper status transition
- I could have also implemented stock count capability

## 4. Production Gap

- I would say the biggest gap would be not having versioned database migration.
