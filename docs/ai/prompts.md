# AI Assistance Disclosure

In accordance with hackathon submission guidelines, this document discloses the use of AI tools in the development of `goboxd`.

## Scope of AI Usage
AI coding assistants were used during the development of this project for:
1. **Architecture Planning**: Brainstorming the async queue-driven execution architecture and discussing edge cases related to concurrent worker starvation.
2. **Boilerplate Generation**: Generating standard REST API boilerplate using the Gin framework and struct definitions for JSON serialization.
3. **Security Analysis**: Discussing Linux capabilities (`SETUID`, `SETPCAP`) and configuring the optimal flags for dropping privileges in Docker.
4. **Documentation**: Assisting in the formulation of clear markdown diagrams (Mermaid) and translating technical concepts into professional documentation.

## Core Engineering Integrity
All core infrastructure code, including the implementation of the `nsjail` execution bindings, Docker runtime orchestration, and concurrent map sync mechanics, were manually designed, reviewed, and validated for correctness. 

AI was used strictly as an accelerator and pair-programmer, never as a replacement for fundamental systems understanding or manual architectural decisions.
