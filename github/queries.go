package github

const repoListQuery = `
query($owner: String!, $cursor: String) {
  repositoryOwner(login: $owner) {
    repositories(
      first: 100
      after: $cursor
      orderBy: { field: UPDATED_AT, direction: DESC }
      ownerAffiliations: OWNER
    ) {
      totalCount
      pageInfo {
        hasNextPage
        endCursor
      }
      nodes {
        name
        nameWithOwner
        description
        isPrivate
        isFork
        isArchived
        createdAt
        updatedAt
        pushedAt
        diskUsage
        owner {
          login
          __typename
        }
        defaultBranchRef {
          name
        }
        open: pullRequests(states: OPEN) { totalCount }
        closed: pullRequests(states: CLOSED) { totalCount }
        merged: pullRequests(states: MERGED) { totalCount }
      }
    }
  }
}
`

const prListQuery = `
query($owner: String!, $name: String!, $cursor: String) {
  repository(owner: $owner, name: $name) {
    pullRequests(
      first: 30
      after: $cursor
      orderBy: { field: UPDATED_AT, direction: DESC }
    ) {
      nodes {
        number
        title
        state
        author { login }
        createdAt
        updatedAt
        baseRefName
        headRefName
      }
      pageInfo {
        hasNextPage
        endCursor
      }
    }
  }
}
`
