# Execution & Simulation Engine

Once the Golang Parser successfully generates a valid Abstract Syntax Tree (AST), the final phase is execution. Since this is an educational project, we will not be connecting to real AWS/GCP billing accounts (to avoid costs). Instead, we will build a **Simulation Engine**.

## 1. The AST Walker
The execution engine is essentially an "AST Walker" (an Interpreter). It iterates through the `*ast.Program` node and processes each `ResourceNode` sequentially.

## 2. Semantic Validation
Before simulation, the engine performs a final check:
* **Dependency Check:** If `database_A` has the property `attach_to: "server_B"`, the engine verifies that `server_B` was actually declared in the AST. If not, it throws a `SemanticError`.

## 3. The Simulation Output
When a resource is deemed valid, the execution engine simulates a cloud API call by generating a JSON payload that mimics what AWS/Terraform would output.

**Simulated Console Output:**
```json
[INFO] Executing StratusDSL Plan...

[+] Provisioning Server: my_web_app
    - Region: us-east-1
    - Size: medium
    - Status: SUCCESS (Simulated ID: srv-8f92a1)

[+] Provisioning Database: my_db
    - Engine: postgres
    - Status: SUCCESS (Simulated ID: db-4c77b2)
    - Action: Attached to [srv-8f92a1]

[INFO] Infrastructure Provisioning Complete.
```

## 4. Future Extensibility
While this project simulates the output, the architecture is designed so that the `Simulation Engine` could theoretically be swapped out for an `AWS Engine` that uses the official AWS Go SDK to make real API calls, proving the enterprise viability of the project.
