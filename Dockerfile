FROM nginx:alpine

# Set working directory to nginx html root
WORKDIR /usr/share/nginx/html

# Remove default nginx static assets
RUN rm -rf ./*

# Copy project static files
COPY index.html ./index.html
COPY src/ ./src/

# Expose HTTP port 80
EXPOSE 80

# Healthcheck to verify web server status
HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost/ || exit 1

# Start nginx in the foreground
CMD ["nginx", "-g", "daemon off;"]
