newpost:
	@read -p "Enter post title: " POST_TITLE; \
	POST_SLUG=$$(echo "$$POST_TITLE" | tr '[:upper:]' '[:lower:]' | sed 's/[^a-z0-9_-]/-/g; s/-\{2,\}/-/g; s/^-//; s/-$$//'); \
	hugo new posts/"$$POST_SLUG".md

# Generate resume PDF. Requires: pandoc + BasicTeX (brew install pandoc basictex)
resume-pdf:
	awk 'NR==1&&/^---$$/{f=1;next} f&&/^---$$/{f=0;next} !f&&!/resume-download/' content/resume.md | pandoc -f markdown -o backend/resume.pdf -V geometry:margin=0.7in -V fontsize=10pt --pdf-engine=pdflatex
