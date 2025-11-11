FROM alpine

ARG USER=www

# Install basic dependencies
RUN apk update  &&  apk upgrade  &&  apk add --update --no-interactive \
	# Basic packages
	curl icu-data-full \
	# Bash (for installing tools, like Bun)
	bash \
	# Make
	make \
	# Golang
	go \
	# ZIP Tools
	#zip unzip \
	# `pg_dump` and `psql`
	postgresql-client \
	# Git
	git

# Install NodeJS
RUN apk add --no-interactive nodejs-current

# Install Bun (alongside with NodeJS)
#RUN curl -fsSL https://bun.sh/install | bash  &&  ln -s ~/.bun/bin/bun /usr/local/bin/bun
RUN curl -fsSL https://bun.sh/install | bash  &&  mv ~/.bun/bin/bun /usr/local/bin/bun

# Clear caches
RUN apk cache clean

# Configure Exim4 to send emails from the container
#RUN sed -i "s/dc_eximconfig_configtype='local'/dc_eximconfig_configtype='internet'/g" \
#	/etc/exim/exim.conf  &&  update-exim4.conf

# Add user for the application
RUN addgroup "$USER"  &&  adduser --disabled-password --ingroup "$USER" "$USER"

# Copy application files
COPY --link . /var/www
RUN chown "${USER}:${USER}" -R /var/www

# Set current user and working directory
USER "$USER"
WORKDIR /var/www

# Build all
RUN make

# Run API
CMD [ "/var/www/api/serve/serve", "--port", "8000" ]
