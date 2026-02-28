<div align="center">

# AI-API

🍥 **Next-Generation LLM Gateway and AI Asset Management System**

</div>

## 📝 Project Description

AI-API is an all-in-one AI asset management gateway, based on [New API](https://github.com/Calcium-Ion/new-api) and [One API](https://github.com/songquanpeng/one-api), adapted for enhanced AI capability and customized needs. 

It provides seamless integration of various large language models (LLMs) with easy deployment, comprehensive multi-model support, flexible billing, and advanced permission management.

> [!IMPORTANT]
> - Users must comply with applicable AI service terms, laws, and regulations, and must not use it for illegal purposes.

## 🚀 Quick Start

### Using Docker Compose (Recommended)

```bash
# Clone the project
git clone <your-repo-url>
cd ai-api

# Edit docker-compose.yml configuration
nano docker-compose.yml

# Start the service
docker-compose up -d
```

### Using Docker Commands

**Using SQLite (default):**
```bash
docker run --name ai-api -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  <your-docker-image>:latest
```

## ✨ Key Features

- **Multi-Model Support:** OpenAI, Claude, Google Gemini, and customized models.
- **Intelligent Routing:** Channel weighted random, automatic retry on failure.
- **Data Dashboard:** Visual console and statistical analysis.
- **Payment and Billing:** Pay-per-use model pricing, flexible billing policy configuration.
- **Authorization and Security:** Token grouping, OIDC unified authentication.

## 📜 License

This project is licensed under the [GNU Affero General Public License v3.0 (AGPL-3.0)](./LICENSE).

This is an open-source project developed based on [New API](https://github.com/Calcium-Ion/new-api) (AGPL-3.0 License) and [One API](https://github.com/songquanpeng/one-api) (MIT License).

Please adhere to the open-source obligations of the AGPL-3.0 license when modifying or redistributing this software.
