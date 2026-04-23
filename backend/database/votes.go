package database

import (
    "database/sql"
)

// VoteOnPost adds, updates, or removes a vote on a post
// voteType: 1 = like, -1 = dislike, 0 = remove vote
func VoteOnPost(userID, postID, voteType int) error {
    if voteType == 0 {
        // Remove vote
        query := `DELETE FROM post_votes WHERE user_id = ? AND post_id = ?`
        _, err := DB.Exec(query, userID, postID)
        return err
    }
    
    // Insert or update vote
    query := `
        INSERT INTO post_votes (user_id, post_id, vote_type) 
        VALUES (?, ?, ?)
        ON CONFLICT(user_id, post_id) DO UPDATE SET vote_type = ?
    `
    _, err := DB.Exec(query, userID, postID, voteType, voteType)
    return err
}

// VoteOnComment adds, updates, or removes a vote on a comment
func VoteOnComment(userID, commentID, voteType int) error {
    if voteType == 0 {
        query := `DELETE FROM comment_votes WHERE user_id = ? AND comment_id = ?`
        _, err := DB.Exec(query, userID, commentID)
        return err
    }
    
    query := `
        INSERT INTO comment_votes (user_id, comment_id, vote_type) 
        VALUES (?, ?, ?)
        ON CONFLICT(user_id, comment_id) DO UPDATE SET vote_type = ?
    `
    _, err := DB.Exec(query, userID, commentID, voteType, voteType)
    return err
}

// GetPostVoteCount returns like and dislike counts for a post
func GetPostVoteCount(postID int) (likes, dislikes int, err error) {
    query := `
        SELECT 
            COALESCE(SUM(CASE WHEN vote_type = 1 THEN 1 ELSE 0 END), 0) as likes,
            COALESCE(SUM(CASE WHEN vote_type = -1 THEN 1 ELSE 0 END), 0) as dislikes
        FROM post_votes
        WHERE post_id = ?
    `
    err = DB.QueryRow(query, postID).Scan(&likes, &dislikes)
    return
}

// GetCommentVoteCount returns like and dislike counts for a comment
func GetCommentVoteCount(commentID int) (likes, dislikes int, err error) {
    query := `
        SELECT 
            COALESCE(SUM(CASE WHEN vote_type = 1 THEN 1 ELSE 0 END), 0) as likes,
            COALESCE(SUM(CASE WHEN vote_type = -1 THEN 1 ELSE 0 END), 0) as dislikes
        FROM comment_votes
        WHERE comment_id = ?
    `
    err = DB.QueryRow(query, commentID).Scan(&likes, &dislikes)
    return
}

// GetUserPostVote returns the vote type for a user on a post
func GetUserPostVote(userID, postID int) (voteType int, err error) {
    query := `SELECT vote_type FROM post_votes WHERE user_id = ? AND post_id = ?`
    err = DB.QueryRow(query, userID, postID).Scan(&voteType)
    if err == sql.ErrNoRows {
        return 0, nil // No vote found
    }
    return
}

// GetUserCommentVote returns the vote type for a user on a comment
func GetUserCommentVote(userID, commentID int) (voteType int, err error) {
    query := `SELECT vote_type FROM comment_votes WHERE user_id = ? AND comment_id = ?`
    err = DB.QueryRow(query, userID, commentID).Scan(&voteType)
    if err == sql.ErrNoRows {
        return 0, nil
    }
    return
}
