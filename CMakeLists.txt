cmake_minimum_required(VERSION 3.16)
project(workspace-manager NONE)

set(SOURCE_DIR ${CMAKE_CURRENT_SOURCE_DIR})
set(BINARY ${SOURCE_DIR}/workspace-manager)

add_custom_target(test
    COMMAND go test ./...
    WORKING_DIRECTORY ${SOURCE_DIR}
    COMMENT "Running tests"
)

add_custom_target(frontend-build
    COMMAND npm run build
    WORKING_DIRECTORY ${SOURCE_DIR}/web
    COMMENT "Building frontend"
)

add_custom_target(build
    COMMAND go build -o ${BINARY} .
    WORKING_DIRECTORY ${SOURCE_DIR}
    COMMENT "Building workspace-manager"
)
add_dependencies(build test)
add_dependencies(build frontend-build)

add_custom_target(deploy ALL
    COMMAND systemctl --user restart workspace-manager
    WORKING_DIRECTORY ${SOURCE_DIR}
    COMMENT "Restarting workspace-manager service"
)
add_dependencies(deploy build)
