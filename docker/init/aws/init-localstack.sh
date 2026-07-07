#!/bin/bash

# Create S3 bucket
awslocal  s3 mb s3://ecommerce-uploads

echo "Localstack initialized"