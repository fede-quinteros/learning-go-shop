#!/bin/bash

# Create S3 bucket
awslocal  s3 mb s3://ecommerce-uploads

# Create SQS queue
awslocal sqs create-queue --queue-name ecommerce-events

echo "Localstack initialized"